use std::collections::VecDeque;
use std::io::{BufWriter, Read, Write};
use std::time::Instant;

use anyhow::{Result, bail};
use hashbrown::HashMap;
use serde::Serialize;
use source2_demo::prelude::*;
use source2_demo::proto::*;

use crate::blob::create_parsed_data_blob;
use crate::decompress::read_all_decompressed;
use crate::entry::{Ability, Entry, Item};
use crate::visitors::CombatLogAnnotations;
use crate::wards::{WardClass, WardEvent, Wards, WardsObserver};

#[inline]
fn get_prop<'a, T>(entity: &'a Entity, name: &str) -> Option<T>
where
    &'a FieldValue: TryInto<T>,
{
    entity.get_property(name).ok().and_then(|v| v.try_into().ok())
}

const NUM_PLAYERS: usize = 10;
const INVALID_HANDLE: usize = 0xFFFFFF;
const DEFAULT_MAX_PINGS: usize = 10000;

#[derive(Debug, Clone, Copy)]
pub struct ParseOptions {
    pub use_buffer: bool,
    pub max_pings: usize,
    pub collect_stats: bool,
    pub blob: bool,
}

impl Default for ParseOptions {
    fn default() -> Self {
        Self {
            use_buffer: true,
            max_pings: DEFAULT_MAX_PINGS,
            collect_stats: false,
            blob: false,
        }
    }
}

#[derive(Debug, Default, Serialize)]
pub struct ParseStats {
    pub entries: usize,
    pub game_build: u32,
    pub final_tick: u32,
    pub game_start_time: i32,
    pub epilogue_seen: bool,
    pub duration_ms: f64,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub type_counts: Option<HashMap<String, usize>>,
}

#[inline]
fn round_f32(v: f32) -> i32 {
    (v as f64 + 0.5).floor() as i32
}

#[inline]
fn precise_location(cell: i32, vec: f32) -> Option<f32> {
    if !vec.is_finite() {
        return None;
    }
    Some((cell as f32 * 128.0 + vec) / 128.0)
}

fn upper_camel_to_screaming_snake(name: &str) -> String {
    let mut out = String::with_capacity(name.len() + 8);
    let mut prev: Option<char> = None;
    let mut chars = name.chars().peekable();
    while let Some(ch) = chars.next() {
        if ch.is_ascii_uppercase() {
            let next_is_lower = chars.peek().is_some_and(|next| next.is_ascii_lowercase());
            let needs_separator = prev.is_some_and(|p| {
                p.is_ascii_lowercase()
                    || p.is_ascii_digit()
                    || (p.is_ascii_uppercase() && next_is_lower)
            });
            if needs_separator {
                out.push('_');
            }
            out.push(ch);
        } else {
            out.push(ch.to_ascii_uppercase());
        }
        prev = Some(ch);
    }
    out
}

fn debug_name_to_screaming_snake(value: impl std::fmt::Debug) -> String {
    upper_camel_to_screaming_snake(&format!("{value:?}"))
}

fn combat_log_names_for_unit(unit: &str) -> [String; 2] {
    let ending = unit.strip_prefix("CDOTA_Unit_Hero_").unwrap_or(unit);
    let mut snake = String::with_capacity(14 + ending.len() + 4);
    snake.push_str("npc_dota_hero");
    for ch in ending.chars() {
        if ch.is_uppercase() {
            snake.push('_');
            for lc in ch.to_lowercase() {
                snake.push(lc);
            }
        } else {
            snake.push(ch);
        }
    }
    [
        format!("npc_dota_hero_{}", ending.to_lowercase()),
        snake,
    ]
}

struct PropCache {
    player_team: [String; 32],
    team_slot: [String; 32],
    player_steam_id: [String; 32],
    selected_hero_id: [String; 32],
    selected_hero_handle: [String; 32],
    selected_hero_variant: [String; 32],
    has_repicked: [String; 32],
    has_randomed: [String; 32],
    has_predicted_victory: [String; 32],
    first_blood_claimed: [String; 32],
    team_fight_partic: [String; 32],
    level: [String; 32],
    kills: [String; 32],
    deaths: [String; 32],
    assists: [String; 32],
    badge_xp: [String; 32],
    deny_count: [String; 16],
    obs_placed: [String; 16],
    sen_placed: [String; 16],
    creeps_stacked: [String; 16],
    camps_stacked: [String; 16],
    rune_pickups: [String; 16],
    tower_kills: [String; 16],
    roshan_kills: [String; 16],
    net_worth: [String; 16],
    hero_damage: [String; 16],
    total_earned_gold: [String; 16],
    last_hit_count: [String; 16],
    total_earned_xp: [String; 16],
    stuns: [String; 16],
    tower_damage: [String; 16],
    hero_items: [String; 8],
    hero_abilities: [String; 32],
    hero_vec_abilities: [String; 32],
    banned_heroes: [String; 14],
    selected_draft_heroes: [String; 10],
}

impl Default for PropCache {
    fn default() -> Self {
        let make32 = |f: fn(usize) -> String| std::array::from_fn::<String, 32, _>(f);
        let make16 = |f: fn(usize) -> String| std::array::from_fn::<String, 16, _>(f);
        Self {
            player_team: make32(|i| format!("m_vecPlayerData.{i:04}.m_iPlayerTeam")),
            team_slot: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iTeamSlot")),
            player_steam_id: make32(|i| format!("m_vecPlayerData.{i:04}.m_iPlayerSteamID")),
            selected_hero_id: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_nSelectedHeroID")),
            selected_hero_handle: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_hSelectedHero")),
            selected_hero_variant: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_nSelectedHeroVariant")),
            has_repicked: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_bHasRepicked")),
            has_randomed: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_bHasRandomed")),
            has_predicted_victory: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_bHasPredictedVictory")),
            first_blood_claimed: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iFirstBloodClaimed")),
            team_fight_partic: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_flTeamFightParticipation")),
            level: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iLevel")),
            kills: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iKills")),
            deaths: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iDeaths")),
            assists: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_iAssists")),
            badge_xp: make32(|i| format!("m_vecPlayerTeamData.{i:04}.m_unSelectedHeroBadgeXP")),
            deny_count: make16(|i| format!("m_vecDataTeam.{i:04}.m_iDenyCount")),
            obs_placed: make16(|i| format!("m_vecDataTeam.{i:04}.m_iObserverWardsPlaced")),
            sen_placed: make16(|i| format!("m_vecDataTeam.{i:04}.m_iSentryWardsPlaced")),
            creeps_stacked: make16(|i| format!("m_vecDataTeam.{i:04}.m_iCreepsStacked")),
            camps_stacked: make16(|i| format!("m_vecDataTeam.{i:04}.m_iCampsStacked")),
            rune_pickups: make16(|i| format!("m_vecDataTeam.{i:04}.m_iRunePickups")),
            tower_kills: make16(|i| format!("m_vecDataTeam.{i:04}.m_iTowerKills")),
            roshan_kills: make16(|i| format!("m_vecDataTeam.{i:04}.m_iRoshanKills")),
            net_worth: make16(|i| format!("m_vecDataTeam.{i:04}.m_iNetWorth")),
            hero_damage: make16(|i| format!("m_vecDataTeam.{i:04}.m_flHeroDamage")),
            total_earned_gold: make16(|i| format!("m_vecDataTeam.{i:04}.m_iTotalEarnedGold")),
            last_hit_count: make16(|i| format!("m_vecDataTeam.{i:04}.m_iLastHitCount")),
            total_earned_xp: make16(|i| format!("m_vecDataTeam.{i:04}.m_iTotalEarnedXP")),
            stuns: make16(|i| format!("m_vecDataTeam.{i:04}.m_fStuns")),
            tower_damage: make16(|i| format!("m_vecDataTeam.{i:04}.m_flTowerDamage")),
            hero_items: std::array::from_fn(|i| format!("m_hItems.{i:04}")),
            hero_abilities: make32(|i| format!("m_hAbilities.{i:04}")),
            hero_vec_abilities: make32(|i| format!("m_vecAbilities.{i:04}")),
            banned_heroes: std::array::from_fn(|i| format!("m_pGameRules.m_BannedHeroes.{i:04}")),
            selected_draft_heroes: std::array::from_fn(|i| format!("m_pGameRules.m_SelectedHeroes.{i:04}")),
        }
    }
}

struct OpenDotaObserver {
    props: PropCache,
    opts: ParseOptions,
    ndjson_out: Option<BufWriter<Vec<u8>>>,
    final_entries: Vec<Entry>,
    log_buffer: Option<VecDeque<Entry>>,
    combat_log: CombatLogAnnotations,

    game_time: i32,
    game_start_time: i32,
    next_interval: i32,
    has_interval: bool,
    init_done: bool,
    post_game: bool,
    epilogue: bool,

    valid_indices: [usize; NUM_PLAYERS],
    name_to_slot: HashMap<String, i32>,
    abilities_tracking: HashMap<String, HashMap<String, i32>>,
    abilities_track_empty: bool,
    combat_log_names_by_unit: HashMap<String, [String; 2]>,
    steam_id_to_player_slot: HashMap<u64, i32>,
    cosmetics_map: HashMap<i32, i32>,
    dota_plus_xp_map: HashMap<i32, i32>,
    starting_items_written: [bool; NUM_PLAYERS],

    ping_count: usize,
    draft_order_processed: [bool; 24],
    draft_order: i32,
    draft_start_time_processed: bool,
    dota_plus_processed: bool,

    was_paused: bool,
    pause_start_tick: i32,
    pause_start_game_time: i32,

    pr_dirty: bool,
    last_assists: [Option<i32>; NUM_PLAYERS],
    last_deaths: [Option<i32>; NUM_PLAYERS],
    last_kills: [Option<i32>; NUM_PLAYERS],

    game_rules_idx: Option<usize>,
    player_resource_idx: Option<usize>,
    data_dire_idx: Option<usize>,
    data_radiant_idx: Option<usize>,

    entry_count: usize,
    type_counts: Option<HashMap<String, usize>>,
    final_tick: u32,
    game_build: u32,
}

impl Default for OpenDotaObserver {
    fn default() -> Self {
        Self {
            props: PropCache::default(),
            opts: ParseOptions::default(),
            ndjson_out: None,
            final_entries: Vec::new(),
            log_buffer: Some(VecDeque::with_capacity(2048)),
            combat_log: CombatLogAnnotations::default(),
            game_time: 0,
            game_start_time: 0,
            next_interval: 0,
            has_interval: false,
            init_done: false,
            post_game: false,
            epilogue: false,
            valid_indices: [0; NUM_PLAYERS],
            name_to_slot: HashMap::with_capacity(24),
            abilities_tracking: HashMap::with_capacity(16),
            abilities_track_empty: true,
            combat_log_names_by_unit: HashMap::with_capacity(16),
            steam_id_to_player_slot: HashMap::with_capacity(16),
            cosmetics_map: HashMap::with_capacity(128),
            dota_plus_xp_map: HashMap::with_capacity(16),
            starting_items_written: [false; NUM_PLAYERS],
            ping_count: 0,
            draft_order_processed: [false; 24],
            draft_order: 1,
            draft_start_time_processed: false,
            dota_plus_processed: false,
            was_paused: false,
            pause_start_tick: 0,
            pause_start_game_time: 0,
            pr_dirty: false,
            last_assists: [None; NUM_PLAYERS],
            last_deaths: [None; NUM_PLAYERS],
            last_kills: [None; NUM_PLAYERS],
            game_rules_idx: None,
            player_resource_idx: None,
            data_dire_idx: None,
            data_radiant_idx: None,
            entry_count: 0,
            type_counts: None,
            final_tick: 0,
            game_build: 0,
        }
    }
}

impl OpenDotaObserver {
    fn configure(&mut self, opts: ParseOptions) {
        self.opts = opts;
        if opts.blob {
            self.final_entries = Vec::with_capacity(131072);
        } else {
            self.ndjson_out = Some(BufWriter::with_capacity(256 * 1024, Vec::with_capacity(4 * 1024 * 1024)));
        }
        if opts.collect_stats {
            self.type_counts = Some(HashMap::with_capacity(48));
        }
    }

    fn emit(&mut self, mut entry: Entry) -> ObserverResult {
        if !self.epilogue && self.game_start_time == 0 {
            if let Some(buf) = self.log_buffer.as_mut() {
                buf.push_back(entry);
                return Ok(());
            }
        }
        entry.time -= self.game_start_time;
        self.entry_count += 1;
        if let Some(counts) = self.type_counts.as_mut() {
            let t = entry.r#type.as_deref().unwrap_or("");
            if let Some(c) = counts.get_mut(t) {
                *c += 1;
            } else {
                counts.insert(t.to_string(), 1);
            }
        }
        if self.opts.blob {
            self.final_entries.push(entry);
        } else if let Some(out) = self.ndjson_out.as_mut() {
            serde_json::to_writer(&mut *out, &entry)?;
            out.write_all(b"\n")?;
        }
        Ok(())
    }

    fn flush_log_buffer(&mut self) -> ObserverResult {
        if let Some(mut buf) = self.log_buffer.take() {
            while let Some(e) = buf.pop_front() {
                self.emit(e)?;
            }
        }
        Ok(())
    }

    fn get_player_slot(&self, entity: &Entity) -> Option<i32> {
        let slot: i32 = try_property!(entity, "m_nPlayerID")
            .or_else(|| try_property!(entity, "m_iPlayerID"))
            .or_else(|| try_property!(entity, "m_iPlayerOwnerID"))?;
        Some(slot / 2)
    }

    fn assist_slots(&self, cle: &CombatLogEntry) -> Option<Vec<i32>> {
        let raw = cle.assist_players();
        if raw.is_empty() {
            return None;
        }
        let mut slots = Vec::with_capacity(raw.len());
        for &pid in raw {
            for (i, &vi) in self.valid_indices.iter().enumerate() {
                if vi == pid as usize {
                    slots.push(i as i32);
                }
            }
        }
        if slots.is_empty() {
            None
        } else {
            Some(slots)
        }
    }

    fn track_assist_counters(&mut self, pr: &Entity, tick: i32) -> ObserverResult {
        let game_time = self.game_time;
        for i in 0..NUM_PLAYERS {
            let vi = self.valid_indices[i];
            if let Some(v) = get_prop::<i32>(pr, &self.props.assists[vi]) {
                let prev = self.last_assists[i];
                self.last_assists[i] = Some(v);
                if let Some(p) = prev {
                    if v > p {
                        let mut e = Entry::new(game_time);
                        e.r#type = Some("assist_tick".into());
                        e.slot = Some(i as i32);
                        e.value = Some(v - p);
                        e.tick = Some(tick);
                        self.emit(e)?;
                    }
                }
            }
            if let Some(v) = get_prop::<i32>(pr, &self.props.deaths[vi]) {
                let prev = self.last_deaths[i];
                self.last_deaths[i] = Some(v);
                if let Some(p) = prev {
                    if v > p {
                        let mut e = Entry::new(game_time);
                        e.r#type = Some("death_tick".into());
                        e.slot = Some(i as i32);
                        e.value = Some(v - p);
                        e.tick = Some(tick);
                        self.emit(e)?;
                    }
                }
            }
            if let Some(v) = get_prop::<i32>(pr, &self.props.kills[vi]) {
                let prev = self.last_kills[i];
                self.last_kills[i] = Some(v);
                if let Some(p) = prev {
                    if v > p {
                        let mut e = Entry::new(game_time);
                        e.r#type = Some("kill_tick".into());
                        e.slot = Some(i as i32);
                        e.value = Some(v - p);
                        e.tick = Some(tick);
                        self.emit(e)?;
                    }
                }
            }
        }
        Ok(())
    }

    fn get_hero_inventory(&self, ctx: &Context, hero: &Entity) -> Vec<Item> {
        let Ok(entity_names) = ctx.string_tables().get_by_name("EntityNames") else {
            return Vec::new();
        };
        let mut inv = Vec::with_capacity(8);
        for i in 0..8 {
            let Some(item_handle) = get_prop::<usize>(hero, &self.props.hero_items[i]) else {
                continue;
            };
            if item_handle == INVALID_HANDLE {
                continue;
            }
            let Ok(item_ent) = ctx.entities().get_by_handle(item_handle) else {
                continue;
            };
            let Some(name_idx) = get_prop::<usize>(item_ent, "m_pEntity.m_nameStringTableIndex")
                .or_else(|| get_prop::<usize>(item_ent, "m_pEntity.m_nameStringableIndex"))
            else {
                continue;
            };
            let Ok(row) = entity_names.get_row(name_idx) else {
                continue;
            };
            let item_name = row.key();
            if item_name.is_empty() {
                continue;
            }
            let charges = get_prop::<i32>(item_ent, "m_iCurrentCharges").filter(|&c| c != 0);
            let sec_charges = get_prop::<i32>(item_ent, "m_iSecondaryCharges").filter(|&c| c != 0);
            inv.push(Item {
                id: item_name.into(),
                slot: i as i32,
                num_charges: charges,
                num_secondary_charges: sec_charges,
            });
        }
        inv
    }

    fn get_hero_abilities(&self, ctx: &Context, hero: &Entity) -> Vec<Ability> {
        let Ok(entity_names) = ctx.string_tables().get_by_name("EntityNames") else {
            return Vec::new();
        };
        let mut list = Vec::with_capacity(16);
        for i in 0..32 {
            let ab_handle = get_prop::<usize>(hero, &self.props.hero_abilities[i])
                .or_else(|| get_prop::<usize>(hero, &self.props.hero_vec_abilities[i]))
                .unwrap_or(INVALID_HANDLE);
            if ab_handle == INVALID_HANDLE {
                continue;
            }
            let Ok(ab_ent) = ctx.entities().get_by_handle(ab_handle) else {
                continue;
            };
            let Some(name_idx) = get_prop::<usize>(ab_ent, "m_pEntity.m_nameStringTableIndex")
                .or_else(|| get_prop::<usize>(ab_ent, "m_pEntity.m_nameStringableIndex"))
            else {
                continue;
            };
            let Ok(row) = entity_names.get_row(name_idx) else {
                continue;
            };
            let ab_name = row.key();
            if ab_name.is_empty() {
                continue;
            }
            let Some(lvl) = get_prop::<i32>(ab_ent, "m_iLevel") else {
                continue;
            };
            list.push(Ability {
                id: ab_name.into(),
                level: lvl,
            });
        }
        list
    }
}

impl WardsObserver for OpenDotaObserver {
    fn on_ward(
        &mut self,
        ctx: &Context,
        ward_class: WardClass,
        event: WardEvent,
        ward: &Entity,
    ) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        entry.ehandle = Some(ward.handle() as i32);

        if let (Some(cx), Some(cy), Some(cz), Some(vx), Some(vy), Some(vz)) = (
            try_property!(ward, i32, "CBodyComponent.m_cellX"),
            try_property!(ward, i32, "CBodyComponent.m_cellY"),
            try_property!(ward, i32, "CBodyComponent.m_cellZ"),
            try_property!(ward, f32, "CBodyComponent.m_vecX"),
            try_property!(ward, f32, "CBodyComponent.m_vecY"),
            try_property!(ward, f32, "CBodyComponent.m_vecZ"),
        ) {
            entry.x = precise_location(cx, vx);
            entry.y = precise_location(cy, vy);
            entry.z = precise_location(cz, vz);
        }

        let life_state = try_property!(ward, i32, "m_lifeState").unwrap_or(0);
        let entity_left = life_state == 1;
        entry.entityleft = Some(entity_left);

        let mut kind = match ward_class {
            WardClass::Observer => "obs".to_string(),
            WardClass::Sentry => "sen".to_string(),
        };
        if entity_left {
            kind.push_str("_left");
        }
        entry.r#type = Some(kind);

        if let Some(owner_handle) = try_property!(ward, usize, "m_hOwnerEntity") {
            if let Ok(owner) = ctx.entities().get_by_handle(owner_handle) {
                entry.slot = self.get_player_slot(owner);
            }
        }

        if let WardEvent::Killed(killer) = event {
            entry.attackername = Some(killer.into());
        }
        self.emit(entry)
    }
}

#[observer]
#[uses_entities]
#[uses_combat_log]
impl OpenDotaObserver {
    #[on_message]
    fn on_file_info(&mut self, ctx: &Context, file_info: CDemoFileInfo) -> ObserverResult {
        self.final_tick = ctx.tick();
        self.game_build = ctx.game_build();

        let mut cosmetics_entry = Entry::new(0);
        cosmetics_entry.r#type = Some("cosmetics".into());
        cosmetics_entry.key = Some(serde_json::to_string(&self.cosmetics_map)?);
        self.emit(cosmetics_entry)?;

        let mut dota_plus_entry = Entry::new(0);
        dota_plus_entry.r#type = Some("dotaplus".into());
        dota_plus_entry.key = Some(serde_json::to_string(&self.dota_plus_xp_map)?);
        self.emit(dota_plus_entry)?;

        let mut epilogue_entry = Entry::new(0);
        epilogue_entry.r#type = Some("epilogue".into());
        epilogue_entry.key = Some(serde_json::to_string(&file_info)?);
        self.emit(epilogue_entry)?;

        self.epilogue = true;
        self.flush_log_buffer()?;
        Ok(())
    }

    #[on_message]
    fn on_unit_orders(
        &mut self,
        ctx: &Context,
        order: CDotaUserMsgSpectatorPlayerUnitOrders,
    ) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        entry.r#type = Some("actions".into());
        if let Ok(entity) = ctx.entities().get_by_index(order.entindex() as usize) {
            entry.slot = self.get_player_slot(entity);
        }
        entry.key = Some(order.order_type().to_string());
        self.emit(entry)
    }

    #[on_message]
    fn on_location_ping(&mut self, _ctx: &Context, ping: CDotaUserMsgLocationPing) -> ObserverResult {
        self.ping_count += 1;
        let max_pings = if self.opts.max_pings == 0 {
            DEFAULT_MAX_PINGS
        } else {
            self.opts.max_pings
        };
        if self.ping_count > max_pings {
            return Ok(());
        }
        let mut entry = Entry::new(self.game_time);
        entry.r#type = Some("pings".into());
        entry.slot = Some(ping.player_id());
        self.emit(entry)
    }

    #[on_message]
    fn on_chat_event(&mut self, _ctx: &Context, event: CDotaUserMsgChatEvent) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        entry.r#type = Some(debug_name_to_screaming_snake(event.r#type()));
        entry.player1 = Some(event.playerid_1());
        entry.player2 = Some(event.playerid_2());
        entry.value = Some(event.value() as i32);
        self.emit(entry)
    }

    #[on_message]
    fn on_chat_message(&mut self, _ctx: &Context, event: CDotaUserMsgChatMessage) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        let ch = event.channel_type();
        entry.r#type = Some(if ch == 11 {
            "chat".into()
        } else {
            ch.to_string()
        });
        entry.slot = Some(event.source_player_id());
        entry.key = Some(event.message_text().into());
        self.emit(entry)
    }

    #[on_message]
    fn on_chat_wheel(&mut self, _ctx: &Context, event: CDotaUserMsgChatWheel) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        entry.r#type = Some("chatwheel".into());
        entry.slot = Some(event.player_id());
        entry.key = Some(event.chat_message_id().to_string());
        self.emit(entry)
    }

    #[on_message]
    fn on_say_text2(&mut self, ctx: &Context, msg: CUserMessageSayText2) -> ObserverResult {
        let mut entry = Entry::new(self.game_time);
        entry.r#type = Some("chat".into());
        entry.unit = Some(msg.param1().into());
        entry.key = Some(msg.param2().into());
        if let Ok(ent) = ctx.entities().get_by_index(msg.entityindex() as usize) {
            entry.slot = self.get_player_slot(ent);
        }
        self.emit(entry)
    }

    #[on_combat_log]
    fn on_combat_log(&mut self, ctx: &Context, cle: &CombatLogEntry) -> ObserverResult {
        let time = round_f32(cle.timestamp()?);
        self.game_time = time;
        let cl_type = cle.r#type();

        let mut entry = Entry::new(time);
        entry.r#type = Some(debug_name_to_screaming_snake(cl_type));
        entry.attackername = Some(cle.attacker_name().unwrap_or("dota_unknown").into());
        entry.targetname = Some(cle.target_name().unwrap_or("dota_unknown").into());
        entry.sourcename = Some(cle.damage_source_name().unwrap_or("dota_unknown").into());
        entry.targetsourcename = Some(cle.target_source_name().unwrap_or("dota_unknown").into());
        entry.inflictor = Some(cle.inflictor_name().unwrap_or("dota_unknown").into());
        entry.attackerhero = Some(cle.is_attacker_hero().unwrap_or(false));
        entry.targethero = Some(cle.is_target_hero().unwrap_or(false));
        entry.attackerillusion = Some(cle.is_attacker_illusion().unwrap_or(false));
        entry.targetillusion = Some(cle.is_target_illusion().unwrap_or(false));
        entry.value = Some(cle.value().unwrap_or_default() as i32);

        if cl_type == DotaCombatlogTypes::DotaCombatlogDeath
            && cle.is_target_hero().unwrap_or(false)
        {
            entry.tick = Some(ctx.tick() as i32);
            entry.assist_slots = self.assist_slots(cle);
        }

        if let Ok(stun) = cle.stun_duration() {
            if stun.is_finite() && stun > 0.0 {
                entry.stun_duration = Some(stun);
            }
        }
        if let Ok(slow) = cle.slow_duration() {
            if slow.is_finite() && slow > 0.0 {
                entry.slow_duration = Some(slow);
            }
        }

        match cl_type {
            DotaCombatlogTypes::DotaCombatlogPurchase => {
                entry.valuename = cle.value_name().ok().map(|s| s.into());
            }
            DotaCombatlogTypes::DotaCombatlogGold => {
                entry.gold_reason = cle.gold_reason().ok().map(|v| v as i32);
            }
            DotaCombatlogTypes::DotaCombatlogXp => {
                entry.xp_reason = cle.xp_reason().ok().map(|v| v as i32);
            }
            _ => {}
        }

        self.combat_log.annotate(&mut entry, &self.name_to_slot);

        if cl_type == DotaCombatlogTypes::DotaCombatlogGameState {
            let val = cle.value().unwrap_or_default();
            if val == 6 {
                self.post_game = true;
            }
            if val == 5 && self.game_start_time == 0 {
                self.game_start_time = entry.time;
                self.flush_log_buffer()?;
            }
        }

        let cl_ord = cl_type as i32;
        if (0..=18).contains(&cl_ord) {
            self.emit(entry)?;
        }
        Ok(())
    }

    #[on_entity]
    fn on_entity(&mut self, _ctx: &Context, event: EntityEvents, entity: &Entity) -> ObserverResult {
        let class_name = entity.class().name();
        let idx = entity.index() as usize;

        match event {
            EntityEvents::Created => match class_name {
                "CDOTAGamerulesProxy" => self.game_rules_idx = Some(idx),
                "CDOTA_PlayerResource" => {
                    self.player_resource_idx = Some(idx);
                    self.pr_dirty = true;
                    return Ok(());
                }
                "CDOTA_DataDire" => self.data_dire_idx = Some(idx),
                "CDOTA_DataRadiant" => self.data_radiant_idx = Some(idx),
                _ => {}
            },
            EntityEvents::Updated => {
                if class_name == "CDOTA_PlayerResource" {
                    self.pr_dirty = true;
                }
                return Ok(());
            }
            EntityEvents::Deleted => {
                if self.game_rules_idx == Some(idx) {
                    self.game_rules_idx = None;
                } else if self.player_resource_idx == Some(idx) {
                    self.player_resource_idx = None;
                    self.pr_dirty = false;
                } else if self.data_dire_idx == Some(idx) {
                    self.data_dire_idx = None;
                } else if self.data_radiant_idx == Some(idx) {
                    self.data_radiant_idx = None;
                }
                return Ok(());
            }
        }

        if class_name == "CDOTAWearableItem" {
            if let (Some(account_id), Some(item_def_idx)) = (
                try_property!(entity, u64, "m_iAccountID")
                    .or_else(|| try_property!(entity, i32, "m_iAccountID").map(|v| v as u64)),
                try_property!(entity, i32, "m_iItemDefinitionIndex"),
            ) {
                if account_id > 0 {
                    let account_id64 = 76561197960265728u64 + account_id;
                    if let Some(&player_slot) = self.steam_id_to_player_slot.get(&account_id64) {
                        self.cosmetics_map.insert(item_def_idx, player_slot);
                    }
                }
            }
            return Ok(());
        }

        if class_name.starts_with("CDOTA_Item_Tier") && class_name.ends_with("Token") {
            let mut entry = Entry::new(self.game_time);
            entry.r#type = Some("neutral_token".into());
            entry.slot = self.get_player_slot(entity);
            entry.key = Some(
                class_name
                    .strip_prefix("CDOTA_Item_")
                    .unwrap_or(class_name)
                    .into(),
            );
            self.emit(entry)?;
            return Ok(());
        }

        if class_name.starts_with("CDOTA_Item_") {
            let active_drop = try_property!(entity, bool, "m_bIsNeutralActiveDrop");
            let passive_drop = try_property!(entity, bool, "m_bIsNeutralPassiveDrop");
            let drop_team = try_property!(entity, i32, "m_nNeutralDropTeam").unwrap_or(0);
            if drop_team != 0
                && (active_drop.unwrap_or(false) || passive_drop.unwrap_or(false))
            {
                let mut entry = Entry::new(self.game_time);
                entry.r#type = Some("neutral_item_history".into());
                entry.slot = self.get_player_slot(entity);
                entry.key = Some(
                    class_name
                        .strip_prefix("CDOTA_Item_")
                        .unwrap_or(class_name)
                        .into(),
                );
                entry.is_neutral_active_drop = active_drop;
                entry.is_neutral_passive_drop = passive_drop;
                self.emit(entry)?;
            }
        }
        Ok(())
    }

    #[on_tick_start]
    fn on_tick_start(&mut self, ctx: &Context) -> ObserverResult {
        let grp = self
            .game_rules_idx
            .and_then(|i| ctx.entities().get_by_index(i).ok());
        let pr = self
            .player_resource_idx
            .and_then(|i| ctx.entities().get_by_index(i).ok());
        let d_data = self
            .data_dire_idx
            .and_then(|i| ctx.entities().get_by_index(i).ok());
        let r_data = self
            .data_radiant_idx
            .and_then(|i| ctx.entities().get_by_index(i).ok());

        if let Some(pr_ent) = pr {
            if self.init_done && self.pr_dirty {
                self.track_assist_counters(pr_ent, ctx.tick() as i32)?;
                self.pr_dirty = false;
            }
        }

        let mut draft_stage: Option<i32> = None;
        if let Some(grp_ent) = grp {
            draft_stage = try_property!(grp_ent, i32, "m_pGameRules.m_nGameState");

            if let Some(old_time) = try_property!(grp_ent, f32, "m_pGameRules.m_fGameTime") {
                if old_time != 0.0 {
                    self.game_time = round_f32(old_time);
                }
            } else if let Some(is_paused) = try_property!(grp_ent, bool, "m_pGameRules.m_bGamePaused")
            {
                let time_tick = if is_paused {
                    try_property!(grp_ent, i32, "m_pGameRules.m_nPauseStartTick")
                        .unwrap_or(ctx.net_tick() as i32)
                } else {
                    ctx.net_tick() as i32
                };
                let paused_ticks =
                    try_property!(grp_ent, i32, "m_pGameRules.m_nTotalPausedTicks").unwrap_or(0);
                self.game_time = round_f32((time_tick - paused_ticks) as f32 / 30.0);

                if is_paused && !self.was_paused {
                    self.pause_start_tick = time_tick;
                    self.pause_start_game_time = self.game_time;
                    self.was_paused = true;
                } else if !is_paused && self.was_paused {
                    let dur = round_f32((time_tick - self.pause_start_tick) as f32 / 30.0);
                    if dur > 0 {
                        let mut pe = Entry::new(self.pause_start_game_time);
                        pe.r#type = Some("game_paused".into());
                        pe.key = Some("pause_duration".into());
                        pe.value = Some(dur);
                        self.emit(pe)?;
                    }
                    self.was_paused = false;
                }
            }

            if let Some(gs) = try_property!(grp_ent, f32, "m_pGameRules.m_flGameStartTime") {
                let curr_gs = round_f32(gs);
                if self.game_start_time == 0 && curr_gs != 0 {
                    self.game_start_time = curr_gs;
                    self.flush_log_buffer()?;
                }
            }

            if draft_stage == Some(2) {
                if !self.draft_start_time_processed {
                    if let Some(in_ctrl) =
                        try_property!(grp_ent, u64, "m_pGameRules.m_iPlayerIDsInControl")
                    {
                        if in_ctrl != 0 {
                            let mut e = Entry::new(self.game_time);
                            e.r#type = Some("draft_start".into());
                            self.emit(e)?;
                            self.draft_start_time_processed = true;
                        }
                    }
                }

                let mut draft_heroes = [0i32; 24];
                for i in 0..14 {
                    draft_heroes[i] =
                        get_prop::<i32>(grp_ent, &self.props.banned_heroes[i]).unwrap_or(0);
                }
                for i in 0..10 {
                    draft_heroes[14 + i] =
                        get_prop::<i32>(grp_ent, &self.props.selected_draft_heroes[i]).unwrap_or(0);
                }
                for i in 0..24 {
                    if draft_heroes[i] > 0 && !self.draft_order_processed[i] {
                        self.draft_order_processed[i] = true;
                        let mut entry = Entry::new(self.game_time);
                        entry.r#type = Some("draft_timings".into());
                        entry.draft_order = Some(self.draft_order);
                        self.draft_order += 1;
                        entry.pick = Some(i >= 14);
                        entry.hero_id = Some(draft_heroes[i]);
                        entry.draft_active_team =
                            get_prop::<i32>(grp_ent, "m_pGameRules.m_iActiveTeam");
                        if let Some(ex0) =
                            get_prop::<f32>(grp_ent, "m_pGameRules.m_fExtraTimeRemaining.0000")
                        {
                            entry.draft_extime0 = Some(round_f32(ex0));
                        }
                        if let Some(ex1) =
                            get_prop::<f32>(grp_ent, "m_pGameRules.m_fExtraTimeRemaining.0001")
                        {
                            entry.draft_extime1 = Some(round_f32(ex1));
                        }
                        self.emit(entry)?;
                    }
                }
            }

            if !self.has_interval && self.game_time != 0 {
                self.next_interval = self.game_time;
                self.has_interval = true;
            }
        }

        let Some(pr_ent) = pr else {
            return Ok(());
        };

        if !self.init_done {
            let mut added = 0usize;
            let mut has_waiting = false;
            let mut player_entries = Vec::with_capacity(NUM_PLAYERS);
            for i in 0..30 {
                if added >= NUM_PLAYERS {
                    break;
                }
                let Some(player_team) = get_prop::<i32>(pr_ent, &self.props.player_team[i]) else {
                    continue;
                };
                let Some(team_slot) = get_prop::<i32>(pr_ent, &self.props.team_slot[i]) else {
                    continue;
                };
                let Some(steam_id) = get_prop::<u64>(pr_ent, &self.props.player_steam_id[i]) else {
                    continue;
                };
                if player_team == 2 || player_team == 3 {
                    let pslot = if player_team == 3 {
                        team_slot + 128
                    } else {
                        team_slot
                    };
                    let mut pe = Entry::new(self.game_time);
                    pe.r#type = Some("player_slot".into());
                    pe.key = Some(added.to_string());
                    pe.value = Some(pslot);
                    player_entries.push(pe);
                    self.valid_indices[added] = i;
                    added += 1;
                    self.steam_id_to_player_slot.insert(steam_id, pslot);
                } else if player_team == 14 {
                    has_waiting = true;
                    break;
                }
            }
            if !has_waiting && added > 0 {
                for pe in player_entries {
                    self.emit(pe)?;
                }
                self.init_done = true;
            }
        }

        if self.init_done && !self.post_game && self.game_time >= self.next_interval {
            for i in 0..NUM_PLAYERS {
                let vi = self.valid_indices[i];
                let hero = get_prop::<i32>(pr_ent, &self.props.selected_hero_id[vi]).unwrap_or(0);
                let handle =
                    get_prop::<usize>(pr_ent, &self.props.selected_hero_handle[vi]).unwrap_or(0);
                let player_team = get_prop::<i32>(pr_ent, &self.props.player_team[vi]).unwrap_or(0);
                let team_slot = get_prop::<i32>(pr_ent, &self.props.team_slot[vi]).unwrap_or(-1);

                let mut variant = get_prop::<i32>(pr_ent, &self.props.selected_hero_variant[vi]);
                let mut facet_hero_id: Option<i32> = None;

                let data_team = if player_team == 2 { r_data } else { d_data };

                let mut entry = Entry::new(self.game_time);
                entry.r#type = Some("interval".into());
                entry.slot = Some(i as i32);
                entry.stage = draft_stage;

                entry.repicked = get_prop::<bool>(pr_ent, &self.props.has_repicked[vi]);
                entry.randomed = get_prop::<bool>(pr_ent, &self.props.has_randomed[vi]);
                entry.pred_vict = get_prop::<bool>(pr_ent, &self.props.has_predicted_victory[vi]);
                entry.firstblood_claimed =
                    get_prop::<i32>(pr_ent, &self.props.first_blood_claimed[vi]);
                if let Some(tfp) = get_prop::<f32>(pr_ent, &self.props.team_fight_partic[vi]) {
                    if tfp.is_finite() {
                        entry.teamfight_participation = Some(tfp);
                    }
                }
                entry.level = get_prop::<i32>(pr_ent, &self.props.level[vi]);
                entry.kills = get_prop::<i32>(pr_ent, &self.props.kills[vi]);
                entry.deaths = get_prop::<i32>(pr_ent, &self.props.deaths[vi]);
                entry.assists = get_prop::<i32>(pr_ent, &self.props.assists[vi]);

                if let Some(dt) = data_team {
                    if (0..16).contains(&team_slot) {
                        let ts = team_slot as usize;
                        entry.denies = get_prop::<i32>(dt, &self.props.deny_count[ts]);
                        if let Some(obs) = get_prop::<i32>(dt, &self.props.obs_placed[ts]) {
                            entry.obs_placed = Some(obs);
                            entry.observers_placed = Some(obs);
                        }
                        entry.sen_placed = get_prop::<i32>(dt, &self.props.sen_placed[ts]);
                        entry.creeps_stacked = get_prop::<i32>(dt, &self.props.creeps_stacked[ts]);
                        entry.camps_stacked = get_prop::<i32>(dt, &self.props.camps_stacked[ts]);
                        entry.rune_pickups = get_prop::<i32>(dt, &self.props.rune_pickups[ts]);
                        entry.towers_killed = get_prop::<i32>(dt, &self.props.tower_kills[ts]);
                        entry.roshans_killed = get_prop::<i32>(dt, &self.props.roshan_kills[ts]);
                        entry.networth = get_prop::<i32>(dt, &self.props.net_worth[ts]);
                        if let Some(hd) = get_prop::<f32>(dt, &self.props.hero_damage[ts]) {
                            entry.hero_damage = Some(round_f32(hd));
                        }
                        entry.gold = get_prop::<i32>(dt, &self.props.total_earned_gold[ts]);
                        entry.lh = get_prop::<i32>(dt, &self.props.last_hit_count[ts]);
                        entry.xp = get_prop::<i32>(dt, &self.props.total_earned_xp[ts]);
                        if let Some(st) = get_prop::<f32>(dt, &self.props.stuns[ts]) {
                            if st.is_finite() {
                                entry.stuns = Some(st);
                            }
                        }
                        if let Some(td) = get_prop::<f32>(dt, &self.props.tower_damage[ts]) {
                            entry.tower_damage = Some(round_f32(td));
                        }
                    }
                }

                if let Ok(hero_ent) = ctx.entities().get_by_handle(handle) {
                    if let (Some(cx), Some(cy), Some(vx), Some(vy)) = (
                        get_prop::<i32>(hero_ent, "CBodyComponent.m_cellX"),
                        get_prop::<i32>(hero_ent, "CBodyComponent.m_cellY"),
                        get_prop::<f32>(hero_ent, "CBodyComponent.m_vecX"),
                        get_prop::<f32>(hero_ent, "CBodyComponent.m_vecY"),
                    ) {
                        entry.x = precise_location(cx, vx);
                        entry.y = precise_location(cy, vy);
                    }

                    if let Some(fk) = get_prop::<u64>(hero_ent, "m_iHeroFacetKey") {
                        facet_hero_id = Some((fk >> 32) as i32);
                        variant = Some((fk & 0xFF) as i32);
                    }

                    let unit_name = hero_ent.class().name().to_string();
                    entry.unit = Some(unit_name.clone());
                    entry.hero_id = Some(hero);
                    entry.variant = variant;
                    entry.facet_hero_id = facet_hero_id;
                    entry.life_state = get_prop::<i32>(hero_ent, "m_lifeState");

                    if hero > 0 && unit_name.starts_with("CDOTA_Unit_Hero_") {
                        let cl_names = self
                            .combat_log_names_by_unit
                            .entry(unit_name.clone())
                            .or_insert_with(|| combat_log_names_for_unit(&unit_name))
                            .clone();
                        let cl_name = cl_names[0].clone();
                        self.name_to_slot.insert(cl_names[0].clone(), i as i32);
                        self.name_to_slot.insert(cl_names[1].clone(), i as i32);

                        let abilities = self.get_hero_abilities(ctx, hero_ent);
                        for ab in abilities {
                            let prev_lvl = self
                                .abilities_tracking
                                .get(&cl_name)
                                .and_then(|m| m.get(&ab.id))
                                .copied();
                            if prev_lvl != Some(ab.level) || self.abilities_track_empty {
                                let mut ae = Entry::new(self.game_time);
                                ae.r#type = Some("DOTA_ABILITY_LEVEL".into());
                                ae.targetname = Some(cl_name.clone());
                                ae.valuename = Some(ab.id.clone());
                                ae.abilitylevel = Some(ab.level);
                                self.emit(ae)?;
                                self.abilities_tracking
                                    .entry(cl_name.clone())
                                    .or_default()
                                    .insert(ab.id, ab.level);
                                self.abilities_track_empty = false;
                            }
                        }

                        let inv = self.get_hero_inventory(ctx, hero_ent);
                        let player_val = if i < 5 { i as i32 } else { (123 + i) as i32 };

                        if self.game_time - self.game_start_time - 1 == 0 {
                            for item in &inv {
                                let mut se = Entry::new(self.game_time);
                                se.r#type = Some("STARTING_ITEM".into());
                                se.targetname = Some(cl_name.clone());
                                se.valuename = Some(item.id.clone());
                                se.slot = Some(i as i32);
                                se.value = Some(player_val);
                                se.itemslot = Some(item.slot);
                                se.charges = item.num_charges;
                                se.secondary_charges = item.num_secondary_charges;
                                self.emit(se)?;
                            }
                        }

                        if !self.starting_items_written[i] {
                            self.starting_items_written[i] = true;
                            for item in &inv {
                                let mut pe = Entry::new(self.game_time);
                                pe.r#type = Some("DOTA_COMBATLOG_PURCHASE".into());
                                pe.slot = Some(i as i32);
                                pe.value = Some(player_val);
                                pe.valuename = Some(item.id.clone());
                                pe.targetname = Some(cl_name.clone());
                                pe.charges = item.num_charges;
                                self.emit(pe)?;
                            }
                        }
                        entry.hero_inventory = Some(inv);
                    }
                }

                self.emit(entry)?;
            }
            self.next_interval += 1;
        }

        if self.post_game && !self.dota_plus_processed {
            for i in 0..NUM_PLAYERS {
                let xp = get_prop::<i32>(pr_ent, &self.props.badge_xp[i]).unwrap_or(0);
                if let Some(steam_id) = get_prop::<u64>(pr_ent, &self.props.player_steam_id[i]) {
                    if let Some(&pslot) = self.steam_id_to_player_slot.get(&steam_id) {
                        self.dota_plus_xp_map.insert(pslot, xp);
                    }
                }
            }
            self.dota_plus_processed = true;
        }

        Ok(())
    }
}

fn run_parser_instance(
    mut parser: Parser<'_>,
    opts: ParseOptions,
    start: Instant,
) -> Result<(Vec<u8>, ParseStats)> {
    let wards = parser.register_observer::<Wards>();
    let obs = parser.register_observer::<OpenDotaObserver>();
    obs.borrow_mut().configure(opts);
    wards.borrow_mut().register_observer(obs.clone());

    parser.run_to_end()?;

    let mut obs_mut = obs.borrow_mut();
    obs_mut.flush_log_buffer()?;

    let out_bytes = if opts.blob {
        if !obs_mut.epilogue {
            bail!("no epilogue found in replay");
        }
        let blob = create_parsed_data_blob(&obs_mut.final_entries);
        serde_json::to_vec(&blob)?
    } else if let Some(mut bw) = obs_mut.ndjson_out.take() {
        bw.flush()?;
        bw.into_inner()?
    } else {
        Vec::new()
    };

    let stats = ParseStats {
        entries: obs_mut.entry_count,
        game_build: obs_mut.game_build,
        final_tick: obs_mut.final_tick,
        game_start_time: obs_mut.game_start_time,
        epilogue_seen: obs_mut.epilogue,
        duration_ms: start.elapsed().as_secs_f64() * 1000.0,
        type_counts: obs_mut.type_counts.take(),
    };
    Ok((out_bytes, stats))
}

pub fn parse_reader<R: Read + 'static>(
    reader: R,
    opts: ParseOptions,
) -> Result<(Vec<u8>, ParseStats)> {
    let start = Instant::now();
    let data = read_all_decompressed(reader)?;
    let parser = Parser::from_slice(&data)?;
    run_parser_instance(parser, opts, start)
}
