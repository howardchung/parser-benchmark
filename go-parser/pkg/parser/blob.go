package parser

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	teamfightCooldown       = 15
	wkHero                  = "npc_dota_hero_skeleton_king"
	wkReincarnationModifier = "modifier_skeleton_king_reincarnation"
	aegisExpirySeconds      = 300
	wkReviveMaxSeconds      = 4
	goldReasonDeath         = 1
	goldReasonHeroKill      = 12
	smokeModifier           = "modifier_smoke_of_deceit"
	smokeLingerSeconds      = 30
	smokeMaxSeconds         = 35

	deathNormal        = 0
	deathReincarnation = 1
	deathTeamfightHero = 2
)

var (
	dtOffsets          = [...]int{0, 1, -1, 2, -2}
	loggedDeathOffsets = [...]int{1, 0, 2}
)

// ParsedData mirrors opendota.ParsedData returned by /blob.
type ParsedData struct {
	Version        int            `json:"version"`
	MatchID        int64          `json:"match_id"`
	Teamfights     []*Teamfight   `json:"teamfights"`
	Pauses         []Pause        `json:"pauses"`
	Objectives     []Entry        `json:"objectives"`
	Chat           []Entry        `json:"chat"`
	RadiantGoldAdv []int          `json:"radiant_gold_adv"`
	RadiantXPAdv   []int          `json:"radiant_xp_adv"`
	Cosmetics      map[string]int `json:"cosmetics"`
	DraftTimings   []any          `json:"draft_timings"`
	Players        []*PlayerData  `json:"players"`
}

type Pause struct {
	Time     int `json:"time"`
	Duration int `json:"duration"`
}

type Teamfight struct {
	Start     int                `json:"start"`
	End       *int               `json:"end,omitempty"`
	LastDeath int                `json:"last_death"`
	Deaths    int                `json:"deaths"`
	Players   []*TeamfightPlayer `json:"players"`
}

type TeamfightPlayer struct {
	DeathsPos      map[string]map[string]int `json:"deaths_pos"`
	AbilityUses    map[string]int            `json:"ability_uses"`
	AbilityTargets map[string]int            `json:"ability_targets"`
	ItemUses       map[string]int            `json:"item_uses"`
	Killed         map[string]int            `json:"killed"`
	Deaths         int                       `json:"deaths"`
	Buybacks       int                       `json:"buybacks"`
	Damage         int                       `json:"damage"`
	Healing        int                       `json:"healing"`
	GoldDelta      int                       `json:"gold_delta"`
	XPDelta        int                       `json:"xp_delta"`
	XPStart        *int                      `json:"xp_start,omitempty"`
	XPEnd          *int                      `json:"xp_end,omitempty"`
}

type PlayerData struct {
	PlayerSlot              int                       `json:"player_slot"`
	ObsPlaced               *int                      `json:"obs_placed,omitempty"`
	SenPlaced               *int                      `json:"sen_placed,omitempty"`
	CreepsStacked           *int                      `json:"creeps_stacked,omitempty"`
	CampsStacked            *int                      `json:"camps_stacked,omitempty"`
	RunePickups             *int                      `json:"rune_pickups,omitempty"`
	FirstbloodClaimed       *int                      `json:"firstblood_claimed,omitempty"`
	TeamfightParticipation  *float32                  `json:"teamfight_participation,omitempty"`
	TowersKilled            *int                      `json:"towers_killed,omitempty"`
	RoshansKilled           *int                      `json:"roshans_killed,omitempty"`
	ObserversPlaced         *int                      `json:"observers_placed,omitempty"`
	Stuns                   *float32                  `json:"stuns,omitempty"`
	PerformanceOthers       map[string]int            `json:"performance_others,omitempty"`
	MaxHeroHit              Entry                     `json:"max_hero_hit"`
	Times                   []int                     `json:"times"`
	GoldT                   []int                     `json:"gold_t"`
	LHT                     []int                     `json:"lh_t"`
	DNT                     []int                     `json:"dn_t"`
	XPT                     []int                     `json:"xp_t"`
	NetworthT               []int                     `json:"networth_t"`
	CampsStackedT           []int                     `json:"camps_stacked_t"`
	TowerDamageT            []int                     `json:"tower_damage_t"`
	HeroDamageT             []int                     `json:"hero_damage_t"`
	HeroHealingT            []int                     `json:"hero_healing_t"`
	ObsLog                  []Entry                   `json:"obs_log"`
	SenLog                  []Entry                   `json:"sen_log"`
	ObsLeftLog              []Entry                   `json:"obs_left_log"`
	SenLeftLog              []Entry                   `json:"sen_left_log"`
	PurchaseLog             []map[string]any          `json:"purchase_log"`
	KillsLog                []map[string]any          `json:"kills_log"`
	DeathsLog               []map[string]any          `json:"deaths_log"`
	AssistsLog              []map[string]any          `json:"assists_log"`
	BuybackLog              []Entry                   `json:"buyback_log"`
	RunesLog                []map[string]any          `json:"runes_log"`
	ConnectionLog           []Entry                   `json:"connection_log"`
	LanePos                 map[string]map[string]int `json:"lane_pos"`
	Obs                     map[string]map[string]int `json:"obs"`
	Sen                     map[string]map[string]int `json:"sen"`
	Actions                 map[string]int            `json:"actions"`
	Pings                   map[string]int            `json:"pings"`
	Purchase                map[string]int            `json:"purchase"`
	GoldReasons             map[string]int            `json:"gold_reasons"`
	XPReasons               map[string]int            `json:"xp_reasons"`
	Killed                  map[string]int            `json:"killed"`
	ItemUses                map[string]int            `json:"item_uses"`
	AbilityUses             map[string]int            `json:"ability_uses"`
	AbilityTargets          map[string]map[string]int `json:"ability_targets"`
	DamageTargets           map[string]map[string]int `json:"damage_targets"`
	HeroHits                map[string]int            `json:"hero_hits"`
	Damage                  map[string]int            `json:"damage"`
	DamageTaken             map[string]int            `json:"damage_taken"`
	DamageInflictor         map[string]int            `json:"damage_inflictor"`
	Runes                   map[string]int            `json:"runes"`
	KilledBy                map[string]int            `json:"killed_by"`
	KillStreaks             map[string]int            `json:"kill_streaks"`
	MultiKills              map[string]int            `json:"multi_kills"`
	LifeState               map[string]int            `json:"life_state"`
	Healing                 map[string]int            `json:"healing"`
	DamageInflictorReceived map[string]int            `json:"damage_inflictor_received"`
	Randomed                *bool                     `json:"randomed,omitempty"`
	Repicked                *bool                     `json:"repicked,omitempty"`
	PredVict                *bool                     `json:"pred_vict,omitempty"`
	NeutralTokensLog        []map[string]any          `json:"neutral_tokens_log"`
	NeutralItemHistory      []map[string]any          `json:"neutral_item_history"`
}

func newTeamfight(start, lastDeath int) *Teamfight {
	tf := &Teamfight{
		Start:     start,
		LastDeath: lastDeath,
		Players:   make([]*TeamfightPlayer, 10),
	}
	for i := 0; i < 10; i++ {
		tf.Players[i] = &TeamfightPlayer{
			DeathsPos:      make(map[string]map[string]int),
			AbilityUses:    make(map[string]int),
			AbilityTargets: make(map[string]int),
			ItemUses:       make(map[string]int),
			Killed:         make(map[string]int),
		}
	}
	return tf
}

func newPlayerData() *PlayerData {
	zero := 0
	zeroF := float32(0)
	f := false
	return &PlayerData{
		ObsPlaced:               &zero,
		SenPlaced:               &zero,
		CreepsStacked:           &zero,
		CampsStacked:            &zero,
		RunePickups:             &zero,
		FirstbloodClaimed:       &zero,
		TeamfightParticipation:  &zeroF,
		TowersKilled:            &zero,
		RoshansKilled:           &zero,
		ObserversPlaced:         &zero,
		Stuns:                   &zeroF,
		Randomed:                &f,
		Repicked:                &f,
		PredVict:                &f,
		Times:                   make([]int, 0, 64),
		GoldT:                   make([]int, 0, 64),
		LHT:                     make([]int, 0, 64),
		DNT:                     make([]int, 0, 64),
		XPT:                     make([]int, 0, 64),
		NetworthT:               make([]int, 0, 64),
		CampsStackedT:           make([]int, 0, 64),
		TowerDamageT:            make([]int, 0, 64),
		HeroDamageT:             make([]int, 0, 64),
		HeroHealingT:            make([]int, 0, 64),
		ObsLog:                  make([]Entry, 0),
		SenLog:                  make([]Entry, 0),
		ObsLeftLog:              make([]Entry, 0),
		SenLeftLog:              make([]Entry, 0),
		PurchaseLog:             make([]map[string]any, 0, 32),
		KillsLog:                make([]map[string]any, 0, 16),
		DeathsLog:               make([]map[string]any, 0, 16),
		AssistsLog:              make([]map[string]any, 0, 16),
		BuybackLog:              make([]Entry, 0),
		RunesLog:                make([]map[string]any, 0),
		ConnectionLog:           make([]Entry, 0),
		LanePos:                 make(map[string]map[string]int),
		Obs:                     make(map[string]map[string]int),
		Sen:                     make(map[string]map[string]int),
		Actions:                 make(map[string]int),
		Pings:                   make(map[string]int),
		Purchase:                make(map[string]int),
		GoldReasons:             make(map[string]int),
		XPReasons:               make(map[string]int),
		Killed:                  make(map[string]int),
		ItemUses:                make(map[string]int),
		AbilityUses:             make(map[string]int),
		AbilityTargets:          make(map[string]map[string]int),
		DamageTargets:           make(map[string]map[string]int),
		HeroHits:                make(map[string]int),
		Damage:                  make(map[string]int),
		DamageTaken:             make(map[string]int),
		DamageInflictor:         make(map[string]int),
		Runes:                   make(map[string]int),
		KilledBy:                make(map[string]int),
		KillStreaks:             make(map[string]int),
		MultiKills:              make(map[string]int),
		LifeState:               make(map[string]int),
		Healing:                 make(map[string]int),
		DamageInflictorReceived: make(map[string]int),
		NeutralTokensLog:        make([]map[string]any, 0),
		NeutralItemHistory:      make([]map[string]any, 0),
	}
}

func newParsedData() *ParsedData {
	pd := &ParsedData{
		Version:        22,
		MatchID:        0,
		Teamfights:     make([]*Teamfight, 0),
		Pauses:         make([]Pause, 0),
		Objectives:     make([]Entry, 0),
		Chat:           make([]Entry, 0),
		RadiantGoldAdv: make([]int, 0, 64),
		RadiantXPAdv:   make([]int, 0, 64),
		Cosmetics:      make(map[string]int),
		DraftTimings:   make([]any, 0),
		Players:        make([]*PlayerData, 10),
	}
	for i := 0; i < 10; i++ {
		pd.Players[i] = newPlayerData()
	}
	return pd
}

type blobMetadata struct {
	heroToSlot       map[string]int
	slotToPlayerSlot map[int]int
	heroIDToSlot     map[int]int
	abilityLevels    map[string]map[string]int
}

type assistRecord struct {
	time      int
	slot      int
	key       string
	ambiguous bool
}

type countedDeath struct {
	slot       int
	time       *int
	victim     string
	killerSlot *int
	listed     []int
	loggedIdx  int
}

type blobBuilder struct {
	heroHealingMinuteBySlot  map[int]map[int]int
	heroHealingCumBySlot     map[int]int
	aegisPickupsBySlot       map[int][]*[2]int
	reincarnationTimesBySlot map[int][]int
	deadWindowsBySlot        map[int][][2]int
	buybackTimesBySlot       map[int][]int
	deathGoldBySlot          map[int]map[int]int
	killGoldByTeam           map[bool]map[int]int
	killGoldTakenBy          map[string]map[string]any
	lastKillGoldKey          string
	sharedGoldFed            bool
	wkSlot                   *int
	smokeWindowsBySlot       map[int][][2]int
	assistLog                []assistRecord
	creditedKiller           map[int]int // entry index -> slot
}

// CreateParsedDataBlob ports opendota.CreateParsedDataBlob.createParsedDataBlob.
func CreateParsedDataBlob(entries []Entry) *ParsedData {
	meta := processBlobMetadata(entries)
	pd := newParsedData()

	b := &blobBuilder{
		heroHealingMinuteBySlot:  make(map[int]map[int]int),
		heroHealingCumBySlot:     make(map[int]int),
		aegisPickupsBySlot:       make(map[int][]*[2]int),
		reincarnationTimesBySlot: make(map[int][]int),
		deadWindowsBySlot:        make(map[int][][2]int),
		buybackTimesBySlot:       make(map[int][]int),
		deathGoldBySlot:          make(map[int]map[int]int),
		killGoldByTeam:           make(map[bool]map[int]int),
		killGoldTakenBy:          make(map[string]map[string]any),
		smokeWindowsBySlot:       make(map[int][][2]int),
		creditedKiller:           make(map[int]int),
	}

	b.precomputeAll(entries, meta, pd)

	teamfights := make([]*Teamfight, 0, 16)
	var reincarnationDeaths map[int]struct{}
	var currTeamfight *Teamfight

	for idx := range entries {
		e := &entries[idx]
		switch e.Type {
		case "DOTA_COMBATLOG_DAMAGE":
			b.handleDamageCombat(e, pd, meta)
		case "DOTA_COMBATLOG_HEAL":
			b.handleHeal(e, pd, meta)
		case "DOTA_COMBATLOG_DEATH":
			outcome := b.handleDeathCombat(idx, e, pd, meta)
			if outcome == deathReincarnation {
				if reincarnationDeaths == nil {
					reincarnationDeaths = make(map[int]struct{})
				}
				reincarnationDeaths[idx] = struct{}{}
			} else if outcome == deathTeamfightHero {
				if currTeamfight == nullTeamfight {
					currTeamfight = newTeamfight(e.Time-teamfightCooldown, e.Time)
				}
				currTeamfight.LastDeath = e.Time
				currTeamfight.Deaths++
			}
		case "DOTA_COMBATLOG_ABILITY":
			b.handleAbility(e, pd, meta)
		case "DOTA_ABILITY_LEVEL":
			b.handleAbilityLevel(e, meta)
		case "DOTA_COMBATLOG_ITEM":
			b.handleItemUse(e, pd, meta)
		case "DOTA_COMBATLOG_GOLD":
			b.handleGold(e, pd, meta)
		case "DOTA_COMBATLOG_XP":
			b.handleXP(e, pd, meta)
		case "DOTA_COMBATLOG_PURCHASE":
			b.handlePurchase(e, pd, meta)
		case "DOTA_COMBATLOG_BUYBACK":
			b.handleBuyback(e, pd, meta)
		case "DOTA_COMBATLOG_MULTIKILL":
			b.handleMultikill(e, pd, meta)
		case "DOTA_COMBATLOG_KILLSTREAK":
			b.handleKillstreak(e, pd, meta)
		case "pings":
			if p := getBlobPlayer(pd, e.Slot); p != nil {
				p.Pings["0"]++
			}
		case "actions":
			if p := getBlobPlayer(pd, e.Slot); p != nil {
				p.Actions[e.Key]++
			}
		case "CHAT_MESSAGE_RUNE_PICKUP":
			b.handleRunePickup(e, pd)
		case "CHAT_MESSAGE_RECONNECT":
			b.handleConnection(e, pd, meta, "reconnect")
		case "CHAT_MESSAGE_DISCONNECT_WAIT_FOR_RECONNECT":
			b.handleConnection(e, pd, meta, "disconnect")
		case "CHAT_MESSAGE_FIRSTBLOOD":
			b.handleFirstblood(e, pd, meta)
		case "CHAT_MESSAGE_AEGIS", "CHAT_MESSAGE_AEGIS_STOLEN", "CHAT_MESSAGE_DENIED_AEGIS":
			b.handleAegisEvent(e, pd, meta)
		case "CHAT_MESSAGE_ROSHAN_KILL":
			b.handleRoshanKill(e, pd)
		case "CHAT_MESSAGE_MINIBOSS_KILL":
			b.handleMinibossKill(e, pd, meta)
		case "CHAT_MESSAGE_COURIER_LOST":
			b.handleCourierLost(e, pd, meta)
		case "chat", "chatwheel":
			pd.Chat = append(pd.Chat, copyForExpand(e, meta))
		case "interval":
			b.handleInterval(e, pd, meta)
			if e.Time >= 0 && currTeamfight != nil && e.Time-currTeamfight.LastDeath >= teamfightCooldown {
				endTime := e.Time
				currTeamfight.End = &endTime
				if currTeamfight.Deaths >= 3 {
					teamfights = append(teamfights, currTeamfight)
				}
				currTeamfight = nil
			}
		case "obs":
			b.handleWardPlaced(e, pd, meta, true)
		case "sen":
			b.handleWardPlaced(e, pd, meta, false)
		case "obs_left":
			b.handleWardLeft(e, pd, meta, true)
		case "sen_left":
			b.handleWardLeft(e, pd, meta, false)
		case "player_slot":
			if idxSlot, err := strconv.Atoi(e.Key); err == nil && idxSlot >= 0 && idxSlot < len(pd.Players) && e.Value != nil {
				pd.Players[idxSlot].PlayerSlot = *e.Value
			}
		case "cosmetics":
			var cm map[string]int
			if err := json.Unmarshal([]byte(e.Key), &cm); err == nil && cm != nil {
				pd.Cosmetics = cm
			}
		case "neutral_token":
			b.handleNeutralToken(e, pd, meta)
		case "neutral_item_history":
			b.handleNeutralItemHistory(e, pd, meta)
		}
	}

	for _, assist := range b.assistLog {
		s := assist.slot
		if p := getBlobPlayer(pd, &s); p != nil {
			obj := map[string]any{
				"time": assist.time,
				"key":  assist.key,
			}
			if assist.ambiguous {
				obj["ambiguous"] = true
			}
			p.AssistsLog = append(p.AssistsLog, obj)
		}
	}

	populateTeamfights(entries, teamfights, reincarnationDeaths, meta)
	pd.Teamfights = teamfights
	return pd
}

var nullTeamfight *Teamfight = nil

func processBlobMetadata(entries []Entry) *blobMetadata {
	meta := &blobMetadata{
		heroToSlot:       make(map[string]int, 32),
		slotToPlayerSlot: make(map[int]int, 16),
		heroIDToSlot:     make(map[int]int, 16),
		abilityLevels:    make(map[string]map[string]int, 16),
	}
	seenHeroUnit := make(map[string]int, 16)

	for i := range entries {
		e := &entries[i]
		if e.Type == "interval" {
			if e.HeroID != nil && e.Slot != nil && strings.HasPrefix(e.Unit, "CDOTA_Unit_Hero_") {
				prevSlot, seenUnit := seenHeroUnit[e.Unit]
				prevHeroSlot, seenHero := meta.heroIDToSlot[*e.HeroID]
				if seenUnit && prevSlot == *e.Slot && seenHero && prevHeroSlot == *e.Slot {
					continue
				}
				seenHeroUnit[e.Unit] = *e.Slot
				ending := e.Unit[len("CDOTA_Unit_Hero_"):]
				cl1 := "npc_dota_hero_" + strings.ToLower(ending)
				cl2 := "npc_dota_hero" + camelToSnakeWithLeading(ending)
				meta.heroToSlot[cl1] = *e.Slot
				meta.heroToSlot[cl2] = *e.Slot
				meta.heroIDToSlot[*e.HeroID] = *e.Slot
			}
		} else if e.Type == "player_slot" && e.Value != nil {
			if k, err := strconv.Atoi(e.Key); err == nil {
				meta.slotToPlayerSlot[k] = *e.Value
			}
		}
	}
	return meta
}

func (b *blobBuilder) precomputeAll(entries []Entry, meta *blobMetadata, pd *ParsedData) {
	if s, ok := meta.heroToSlot[wkHero]; ok {
		b.wkSlot = intPtr(s)
	}
	lastState := make(map[int]int, 16)
	deadSince := make(map[int]int, 16)
	smokeOpenSince := make(map[int]int, 16)
	heroDeathsByTick := make(map[int][]int)
	deathTicks := make(map[int][]int)
	assistTicks := make([]int, 0, 256)
	killTicks := make([]int, 0, 128)
	goldAdvTime := make(map[int]int, 64)
	xpAdvTime := make(map[int]int, 64)

	for idx := range entries {
		e := &entries[idx]
		switch e.Type {
		case "interval":
			if e.Slot != nil && e.LifeState != nil {
				slot := *e.Slot
				ls := *e.LifeState
				prev, hasPrev := lastState[slot]
				if (!hasPrev || prev == 0) && ls != 0 {
					deadSince[slot] = e.Time
				} else if hasPrev && prev != 0 && ls == 0 {
					if start, ok := deadSince[slot]; ok {
						delete(deadSince, slot)
						b.deadWindowsBySlot[slot] = append(b.deadWindowsBySlot[slot], [2]int{start, e.Time})
					}
				}
				lastState[slot] = ls
			}
			if e.Time >= 0 && e.Time%60 == 0 && e.Slot != nil {
				if pslot, ok := meta.slotToPlayerSlot[*e.Slot]; ok {
					g := 0
					if e.Gold != nil {
						g = *e.Gold
					}
					x := 0
					if e.XP != nil {
						x = *e.XP
					}
					if !isRadiantSlot(pslot) {
						g = -g
						x = -x
					}
					goldAdvTime[e.Time] += g
					xpAdvTime[e.Time] += x
				}
			}
		case "DOTA_COMBATLOG_HEAL":
			if e.Value != nil && e.TargetHero != nil && *e.TargetHero &&
				(e.TargetIllusion == nil || !*e.TargetIllusion) &&
				e.TargetName != "" && e.TargetName != e.SourceName {
				if sourceSlot, ok := meta.heroToSlot[e.SourceName]; ok {
					m := b.heroHealingMinuteBySlot[sourceSlot]
					if m == nil {
						m = make(map[int]int)
						b.heroHealingMinuteBySlot[sourceSlot] = m
					}
					m[minuteBucket(e.Time)] += *e.Value
				}
			}
		case "DOTA_COMBATLOG_GOLD":
			if e.GoldReason != nil && e.TargetName != "" && e.Value != nil {
				slot, hasSlot := meta.heroToSlot[e.TargetName]
				if hasSlot && *e.GoldReason == goldReasonDeath {
					m := b.deathGoldBySlot[slot]
					if m == nil {
						m = make(map[int]int)
						b.deathGoldBySlot[slot] = m
					}
					v := *e.Value
					if v < 0 {
						v = -v
					}
					m[e.Time] += v
				} else if hasSlot && *e.GoldReason == goldReasonHeroKill {
					if pslot, ok := meta.slotToPlayerSlot[slot]; ok {
						rad := isRadiantSlot(pslot)
						m := b.killGoldByTeam[rad]
						if m == nil {
							m = make(map[int]int)
							b.killGoldByTeam[rad] = m
						}
						m[e.Time] += *e.Value
					}
				}
			}
		case "DOTA_COMBATLOG_MODIFIER_ADD":
			if e.TargetName != "" {
				if e.Inflictor == wkReincarnationModifier {
					if slot, ok := meta.heroToSlot[e.TargetName]; ok {
						b.reincarnationTimesBySlot[slot] = append(b.reincarnationTimesBySlot[slot], e.Time)
					}
				} else if e.Inflictor == smokeModifier {
					if slot, ok := meta.heroToSlot[e.TargetName]; ok {
						if _, exists := smokeOpenSince[slot]; !exists {
							smokeOpenSince[slot] = e.Time
						}
					}
				}
			}
		case "DOTA_COMBATLOG_MODIFIER_REMOVE":
			if e.TargetName != "" && e.Inflictor == smokeModifier {
				if slot, ok := meta.heroToSlot[e.TargetName]; ok {
					if start, exists := smokeOpenSince[slot]; exists {
						delete(smokeOpenSince, slot)
						b.smokeWindowsBySlot[slot] = append(b.smokeWindowsBySlot[slot], [2]int{start, e.Time})
					}
				}
			}
		case "DOTA_COMBATLOG_BUYBACK":
			if e.Value != nil {
				b.buybackTimesBySlot[*e.Value] = append(b.buybackTimesBySlot[*e.Value], e.Time)
			}
		case "CHAT_MESSAGE_AEGIS", "CHAT_MESSAGE_AEGIS_STOLEN":
			if e.Player1 != nil {
				pair := [2]int{e.Time, 0}
				b.aegisPickupsBySlot[*e.Player1] = append(b.aegisPickupsBySlot[*e.Player1], &pair)
			}
		case "DOTA_COMBATLOG_DEATH":
			if e.Tick != nil && (e.TargetIllusion == nil || !*e.TargetIllusion) {
				heroDeathsByTick[*e.Tick] = append(heroDeathsByTick[*e.Tick], idx)
			}
		case "assist_tick":
			assistTicks = append(assistTicks, idx)
		case "kill_tick":
			killTicks = append(killTicks, idx)
		case "death_tick":
			if e.Tick != nil && e.Slot != nil {
				deathTicks[*e.Tick] = append(deathTicks[*e.Tick], *e.Slot)
			}
		case "game_paused":
			if e.Key == "pause_duration" && e.Value != nil && *e.Value > 0 {
				pd.Pauses = append(pd.Pauses, Pause{Time: e.Time, Duration: *e.Value})
			}
		}
	}

	for slot, start := range smokeOpenSince {
		b.smokeWindowsBySlot[slot] = append(b.smokeWindowsBySlot[slot], [2]int{start, start + smokeMaxSeconds})
	}

	sortedKeys := make([]int, 0, len(goldAdvTime))
	for k := range goldAdvTime {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Ints(sortedKeys)
	for _, k := range sortedKeys {
		pd.RadiantGoldAdv = append(pd.RadiantGoldAdv, goldAdvTime[k])
		pd.RadiantXPAdv = append(pd.RadiantXPAdv, xpAdvTime[k])
	}

	b.resolveAssistsAndCreditedKills(entries, heroDeathsByTick, deathTicks, assistTicks, killTicks, meta)
}

func (b *blobBuilder) resolveAssistsAndCreditedKills(
	entries []Entry,
	heroDeathsByTick map[int][]int,
	deathTicks map[int][]int,
	assistTicks []int,
	killTicks []int,
	meta *blobMetadata,
) {
	countedByTick := make(map[int][]*countedDeath, len(deathTicks))
	for tick, slots := range deathTicks {
		for _, slot := range slots {
			cd := &countedDeath{slot: slot, loggedIdx: -1}
			loggedIdx := findLoggedDeath(entries, heroDeathsByTick, tick, slot, meta)
			if loggedIdx >= 0 {
				logged := &entries[loggedIdx]
				cd.victim = logged.TargetName
				t := logged.Time
				cd.time = &t
				if ks, ok := meta.heroToSlot[logged.SourceName]; ok {
					cd.killerSlot = intPtr(ks)
				}
				cd.listed = logged.AssistSlots
				cd.loggedIdx = loggedIdx
			} else {
				for heroName, hslot := range meta.heroToSlot {
					if hslot == slot {
						cd.victim = heroName
						break
					}
				}
			}
			countedByTick[tick] = append(countedByTick[tick], cd)
		}
	}

	b.creditKillsWithoutHeroAttacker(entries, killTicks, countedByTick, meta)

	for _, aIdx := range assistTicks {
		inc := &entries[aIdx]
		if inc.Tick == nil || inc.Slot == nil || inc.Value == nil {
			continue
		}
		deaths := countedByTick[*inc.Tick]
		pslot, hasPSlot := meta.slotToPlayerSlot[*inc.Slot]
		if len(deaths) == 0 || !hasPSlot {
			continue
		}
		n := *inc.Value
		enemies := make([]*countedDeath, 0, len(deaths))
		for _, d := range deaths {
			if vslot, ok := meta.slotToPlayerSlot[d.slot]; ok && isRadiantSlot(vslot) != isRadiantSlot(pslot) {
				enemies = append(enemies, d)
			}
		}
		candidates := enemies
		if len(candidates) == 0 {
			candidates = deaths
		}
		if len(candidates) > n {
			notKilled := make([]*countedDeath, 0, len(candidates))
			for _, d := range candidates {
				if d.killerSlot == nil || *d.killerSlot != *inc.Slot {
					notKilled = append(notKilled, d)
				}
			}
			if len(notKilled) >= n {
				candidates = notKilled
			}
		}
		if len(candidates) > n {
			listed := make([]*countedDeath, 0, len(candidates))
			for _, d := range candidates {
				for _, ls := range d.listed {
					if ls == *inc.Slot {
						listed = append(listed, d)
						break
					}
				}
			}
			if len(listed) >= n {
				candidates = listed
			}
		}
		tied := len(candidates) > n
		for i := 0; i < n; i++ {
			ci := i
			if ci >= len(candidates) {
				ci = len(candidates) - 1
			}
			d := candidates[ci]
			t := inc.Time
			if d.time != nil {
				t = *d.time
			}
			b.assistLog = append(b.assistLog, assistRecord{
				time:      t,
				slot:      *inc.Slot,
				key:       d.victim,
				ambiguous: tied,
			})
		}
	}
}

func (b *blobBuilder) creditKillsWithoutHeroAttacker(
	entries []Entry,
	killTicks []int,
	countedByTick map[int][]*countedDeath,
	meta *blobMetadata,
) {
	byTick := make(map[int]map[int]int)
	for _, kIdx := range killTicks {
		k := &entries[kIdx]
		if k.Tick == nil || k.Slot == nil || k.Value == nil {
			continue
		}
		m := byTick[*k.Tick]
		if m == nil {
			m = make(map[int]int, 4)
			byTick[*k.Tick] = m
		}
		m[*k.Slot] += *k.Value
	}
	for tick, counts := range byTick {
		deaths := countedByTick[tick]
		if len(deaths) == 0 {
			continue
		}
		left := make(map[int]int, len(counts))
		for k, v := range counts {
			left[k] = v
		}
		for _, d := range deaths {
			if d.killerSlot != nil && left[*d.killerSlot] > 0 {
				left[*d.killerSlot]--
			}
		}
		for killer, remaining := range left {
			kpslot, hasK := meta.slotToPlayerSlot[killer]
			for c := 0; c < remaining; c++ {
				var pick *countedDeath
				for _, d := range deaths {
					vpslot, hasV := meta.slotToPlayerSlot[d.slot]
					_, already := b.creditedKiller[d.loggedIdx]
					if d.killerSlot == nil && d.loggedIdx >= 0 && !already &&
						hasK && hasV && isRadiantSlot(vpslot) != isRadiantSlot(kpslot) {
						pick = d
						break
					}
				}
				if pick != nil {
					b.creditedKiller[pick.loggedIdx] = killer
				}
			}
		}
	}
}

func findLoggedDeath(entries []Entry, heroDeathsByTick map[int][]int, tick, slot int, meta *blobMetadata) int {
	for _, offset := range loggedDeathOffsets {
		loggedList := heroDeathsByTick[tick-offset]
		if len(loggedList) == 0 {
			continue
		}
		matchIdx := -1
		for _, idx := range loggedList {
			e := &entries[idx]
			if tSlot, ok := meta.heroToSlot[e.TargetName]; ok && tSlot == slot {
				if matchIdx < 0 {
					matchIdx = idx
				} else {
					m := &entries[matchIdx]
					if e.TargetName == m.SourceName && e.TargetName != e.SourceName {
						matchIdx = idx
					}
				}
			}
		}
		if matchIdx >= 0 {
			return matchIdx
		}
	}
	return -1
}

func (b *blobBuilder) consumeReincarnationDeath(slot *int, t int) bool {
	if slot == nil {
		return false
	}
	s := *slot
	for _, r := range b.reincarnationTimesBySlot[s] {
		diff := r - t
		if diff < 0 {
			diff = -diff
		}
		if diff <= 3 {
			return true
		}
	}
	if b.wkSlot != nil && *b.wkSlot == s {
		for _, w := range b.deadWindowsBySlot[s] {
			if w[0] >= t-1 && w[0] <= t+3 && w[1]-w[0] <= wkReviveMaxSeconds && !b.hasBuybackBetween(s, w[0], w[1]) {
				return true
			}
		}
	}
	for _, p := range b.aegisPickupsBySlot[s] {
		if p[1] == 0 && t >= p[0] && t <= p[0]+aegisExpirySeconds {
			p[1] = 1
			return true
		}
	}
	return false
}

func (b *blobBuilder) hasBuybackBetween(slot, from, to int) bool {
	for _, t := range b.buybackTimesBySlot[slot] {
		if t >= from && t <= to {
			return true
		}
	}
	return false
}

func (b *blobBuilder) wasSmoked(slot *int, t int) bool {
	if slot == nil {
		return false
	}
	for _, w := range b.smokeWindowsBySlot[*slot] {
		if t >= w[0] && t <= w[1]+smokeLingerSeconds {
			return true
		}
	}
	return false
}

func (b *blobBuilder) lookupDeathGold(slot *int, t int) int {
	if slot == nil {
		return 0
	}
	byTime := b.deathGoldBySlot[*slot]
	if byTime == nil {
		return 0
	}
	for _, dt := range dtOffsets {
		if v, ok := byTime[t+dt]; ok {
			delete(byTime, t+dt)
			return v
		}
	}
	return 0
}

func (b *blobBuilder) lookupKillGold(receivingRad *bool, t int) int {
	if receivingRad == nil {
		return 0
	}
	rad := *receivingRad
	byTime := b.killGoldByTeam[rad]
	prefix := "false:"
	if rad {
		prefix = "true:"
	}
	if byTime != nil {
		for _, dt := range dtOffsets {
			if v, ok := byTime[t+dt]; ok {
				delete(byTime, t+dt)
				b.lastKillGoldKey = prefix + strconv.Itoa(t+dt)
				return v
			}
		}
	}
	for _, dt := range dtOffsets {
		if other, ok := b.killGoldTakenBy[prefix+strconv.Itoa(t+dt)]; ok {
			other["gold_fed_shared"] = true
			b.sharedGoldFed = true
			break
		}
	}
	return 0
}

func (b *blobBuilder) lookupTimeDead(slot *int, t int) *int {
	if slot == nil {
		return nil
	}
	for _, w := range b.deadWindowsBySlot[*slot] {
		if w[0] >= t-1 && w[0] <= t+3 {
			return intPtr(w[1] - w[0])
		}
	}
	return nil
}

func (b *blobBuilder) greevilsGreed(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if e.GreevilsGreedStack == nil {
		return
	}
	alchSlot, ok := meta.heroToSlot["npc_dota_hero_alchemist"]
	if !ok || alchSlot < 0 || alchSlot >= len(pd.Players) {
		return
	}
	p := pd.Players[alchSlot]
	goldStack := *e.GreevilsGreedStack * 3
	if goldStack > 18 {
		goldStack = 18
	}
	if p.PerformanceOthers == nil {
		p.PerformanceOthers = make(map[string]int, 4)
	}
	p.PerformanceOthers["greevils_greed_gold"] += 3 + goldStack
}

func (b *blobBuilder) handleDamageCombat(e *Entry, pd *ParsedData, meta *blobMetadata) {
	unit := e.SourceName
	key := computeIllusionString(e.TargetName, e.TargetIllusion)
	inflictor := translateMapKey(e.Inflictor)
	val := 1
	if e.Value != nil {
		val = *e.Value
	}

	damageSlot := e.Slot
	if damageSlot == nil {
		if s, ok := meta.heroToSlot[unit]; ok {
			damageSlot = intPtr(s)
		}
	}
	if dp := getBlobPlayer(pd, damageSlot); dp != nil {
		dp.Damage[key] += val
	}

	if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) {
		var targetPlayer *PlayerData
		if ts, ok := meta.heroToSlot[key]; ok {
			targetPlayer = getBlobPlayer(pd, &ts)
			if targetPlayer != nil {
				targetPlayer.DamageTaken[unit] += val
			}
		}
		var unitSlot *int
		var unitPlayer *PlayerData
		if us, ok := meta.heroToSlot[unit]; ok {
			unitSlot = intPtr(us)
			unitPlayer = getBlobPlayer(pd, unitSlot)
		}
		if unitPlayer != nil {
			evVal := 0
			if e.Value != nil {
				evVal = *e.Value
			}
			addNestedMapInt(unitPlayer.DamageTargets, inflictor, translateMapKey(e.TargetName), evVal)
			unitPlayer.HeroHits[inflictor]++
		}
		if key != unit {
			if unitPlayer != nil {
				unitPlayer.DamageInflictor[inflictor] += val
				if e.Value != nil && (unitPlayer.MaxHeroHit.Value == nil || *e.Value > *unitPlayer.MaxHeroHit.Value) {
					mh := Entry{
						Type:      "max_hero_hit",
						Time:      e.Time,
						Max:       boolPtr(true),
						Inflictor: translateString(e.Inflictor),
						Unit:      unit,
						Key:       key,
						Value:     intPtr(*e.Value),
						Slot:      unitSlot,
					}
					if unitSlot != nil {
						if ps, ok := meta.slotToPlayerSlot[*unitSlot]; ok {
							mh.PlayerSlot = intPtr(ps)
						}
					}
					unitPlayer.MaxHeroHit = mh
				}
			}
			if strings.Contains(e.SourceName, "npc_dota_hero_") && targetPlayer != nil {
				targetPlayer.DamageInflictorReceived[inflictor] += val
			}
		}
	}
}

func (b *blobBuilder) handleHeal(e *Entry, pd *ParsedData, meta *blobMetadata) {
	slot := e.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[e.SourceName]; ok {
			slot = intPtr(s)
		}
	}
	if p := getBlobPlayer(pd, slot); p != nil {
		key := computeIllusionString(e.TargetName, e.TargetIllusion)
		val := 1
		if e.Value != nil {
			val = *e.Value
		}
		p.Healing[key] += val
	}
}

func (b *blobBuilder) handleDeathCombat(idx int, e *Entry, pd *ParsedData, meta *blobMetadata) int {
	unit := e.SourceName
	key := computeIllusionString(e.TargetName, e.TargetIllusion)
	if strings.Contains(e.TargetName, "_tower") ||
		strings.Contains(e.TargetName, "_rax_") ||
		strings.Contains(e.TargetName, "_healers") ||
		strings.Contains(e.TargetName, "_fort") {
		bk := Entry{
			Time: e.Time,
			Type: "building_kill",
			Unit: unit,
			Key:  key,
		}
		if s, ok := meta.heroToSlot[unit]; ok {
			bk.Slot = intPtr(s)
			if ps, ok := meta.slotToPlayerSlot[s]; ok {
				bk.PlayerSlot = intPtr(ps)
			}
		}
		pd.Objectives = append(pd.Objectives, bk)
	}

	var victimSlot *int
	if vs, ok := meta.heroToSlot[key]; ok {
		victimSlot = intPtr(vs)
	}
	if b.consumeReincarnationDeath(victimSlot, e.Time) {
		return deathReincarnation
	}

	suicide := e.AttackerName != "" && e.AttackerName == key && (e.AttackerIllusion == nil || !*e.AttackerIllusion)
	if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) {
		var recvRad *bool
		if victimSlot != nil {
			if vps, ok := meta.slotToPlayerSlot[*victimSlot]; ok {
				r := !isRadiantSlot(vps)
				recvRad = &r
			}
		}
		goldLost := b.lookupDeathGold(victimSlot, e.Time)
		b.lastKillGoldKey = ""
		b.sharedGoldFed = false
		goldFed := 0
		if !suicide {
			goldFed = b.lookupKillGold(recvRad, e.Time)
		}
		timeDead := b.lookupTimeDead(victimSlot, e.Time)
		obj := map[string]any{
			"time":      e.Time,
			"key":       unit,
			"gold_lost": goldLost,
			"gold_fed":  goldFed,
		}
		if b.sharedGoldFed {
			obj["gold_fed_shared"] = true
		}
		if timeDead != nil {
			obj["time_dead"] = *timeDead
		}
		if vp := getBlobPlayer(pd, victimSlot); vp != nil {
			vp.DeathsLog = append(vp.DeathsLog, obj)
		}
		if b.lastKillGoldKey != "" {
			b.killGoldTakenBy[b.lastKillGoldKey] = obj
		}
	}

	if suicide {
		return deathNormal
	}

	if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) && strings.HasPrefix(key, "npc_dota_hero_") {
		var killerSlot *int
		if ks, ok := meta.heroToSlot[unit]; ok {
			killerSlot = intPtr(ks)
		} else if ks, ok := b.creditedKiller[idx]; ok {
			killerSlot = intPtr(ks)
		}
		if kp := getBlobPlayer(pd, killerSlot); kp != nil {
			killObj := map[string]any{
				"time": e.Time,
				"key":  key,
			}
			if e.TrackedDeath != nil {
				killObj["tracked_death"] = *e.TrackedDeath
				killObj["tracked_sourcename"] = e.TrackedSourceName
			}
			if b.wasSmoked(killerSlot, e.Time) {
				killObj["smoke"] = true
			}
			kp.KillsLog = append(kp.KillsLog, killObj)
		}
		if vp := getBlobPlayer(pd, victimSlot); vp != nil {
			vp.KilledBy[unit]++
		}
	}

	killedSlot := e.Slot
	if killedSlot == nil {
		if ks, ok := meta.heroToSlot[unit]; ok {
			killedSlot = intPtr(ks)
		}
	}
	if kp := getBlobPlayer(pd, killedSlot); kp != nil {
		kp.Killed[key]++
		b.greevilsGreed(e, pd, meta)
	}

	if e.TargetHero != nil && *e.TargetHero && e.TargetIllusion != nil && !*e.TargetIllusion {
		return deathTeamfightHero
	}
	return deathNormal
}

func (b *blobBuilder) handleAbility(e *Entry, pd *ParsedData, meta *blobMetadata) {
	slot, ok := meta.heroToSlot[e.AttackerName]
	if !ok {
		return
	}
	p := getBlobPlayer(pd, &slot)
	if p == nil {
		return
	}
	inflictor := translateMapKey(e.Inflictor)
	p.AbilityUses[inflictor]++
	if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) {
		addNestedMapInt(p.AbilityTargets, inflictor, translateMapKey(e.TargetName), 1)
	}
}

func (b *blobBuilder) handleAbilityLevel(e *Entry, meta *blobMetadata) {
	if e.AbilityLevel == nil {
		return
	}
	m := meta.abilityLevels[e.TargetName]
	if m == nil {
		m = make(map[string]int)
		meta.abilityLevels[e.TargetName] = m
	}
	m[translateMapKey(e.ValueName)] = *e.AbilityLevel
}

func (b *blobBuilder) handleItemUse(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if slot, ok := meta.heroToSlot[e.AttackerName]; ok {
		if p := getBlobPlayer(pd, &slot); p != nil {
			p.ItemUses[translateMapKey(e.Inflictor)]++
		}
	}
}

func (b *blobBuilder) handleGold(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if slot, ok := meta.heroToSlot[e.TargetName]; ok {
		if p := getBlobPlayer(pd, &slot); p != nil {
			key := "null"
			if e.GoldReason != nil {
				key = strconv.Itoa(*e.GoldReason)
			}
			val := 1
			if e.Value != nil {
				val = *e.Value
			}
			p.GoldReasons[key] += val
		}
	}
}

func (b *blobBuilder) handleXP(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if slot, ok := meta.heroToSlot[e.TargetName]; ok {
		if p := getBlobPlayer(pd, &slot); p != nil {
			key := "null"
			if e.XPReason != nil {
				key = strconv.Itoa(*e.XPReason)
			}
			val := 1
			if e.Value != nil {
				val = *e.Value
			}
			p.XPReasons[key] += val
		}
	}
}

func (b *blobBuilder) handlePurchase(e *Entry, pd *ParsedData, meta *blobMetadata) {
	slot, ok := meta.heroToSlot[e.TargetName]
	if !ok {
		return
	}
	p := getBlobPlayer(pd, &slot)
	if p == nil {
		return
	}
	key := translateString(e.ValueName)
	mapKey := key
	if mapKey == "" {
		mapKey = "null"
	}
	p.Purchase[mapKey]++
	if key != "" && !strings.HasPrefix(key, "recipe_") {
		obj := map[string]any{
			"time": e.Time,
			"key":  key,
		}
		maxCharges := 1
		if key == "tango" {
			maxCharges = 3
		}
		if e.Charges != nil && *e.Charges > maxCharges {
			obj["charges"] = *e.Charges
		}
		p.PurchaseLog = append(p.PurchaseLog, obj)
	}
}

func (b *blobBuilder) handleBuyback(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if p := getBlobPlayer(pd, e.Value); p != nil {
		bb := Entry{
			Time: e.Time,
			Slot: e.Value,
			Type: "buyback_log",
		}
		if e.Value != nil {
			if ps, ok := meta.slotToPlayerSlot[*e.Value]; ok {
				bb.PlayerSlot = intPtr(ps)
			}
		}
		p.BuybackLog = append(p.BuybackLog, bb)
	}
}

func (b *blobBuilder) handleMultikill(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if slot, ok := meta.heroToSlot[e.AttackerName]; ok && e.Value != nil {
		if p := getBlobPlayer(pd, &slot); p != nil {
			p.MultiKills[strconv.Itoa(*e.Value)]++
		}
	}
}

func (b *blobBuilder) handleKillstreak(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if slot, ok := meta.heroToSlot[e.AttackerName]; ok && e.Value != nil {
		if p := getBlobPlayer(pd, &slot); p != nil {
			p.KillStreaks[strconv.Itoa(*e.Value)]++
		}
	}
}

func (b *blobBuilder) handleRunePickup(e *Entry, pd *ParsedData) {
	if p := getBlobPlayer(pd, e.Player1); p != nil && e.Value != nil {
		key := strconv.Itoa(*e.Value)
		p.Runes[key]++
		p.RunesLog = append(p.RunesLog, map[string]any{
			"time": e.Time,
			"key":  key,
		})
	}
}

func (b *blobBuilder) handleConnection(e *Entry, pd *ParsedData, meta *blobMetadata, event string) {
	if p := getBlobPlayer(pd, e.Player1); p != nil {
		conn := Entry{
			Time:  e.Time,
			Type:  "connection_log",
			Slot:  e.Player1,
			Event: event,
		}
		if e.Player1 != nil {
			if ps, ok := meta.slotToPlayerSlot[*e.Player1]; ok {
				conn.PlayerSlot = intPtr(ps)
			}
		}
		p.ConnectionLog = append(p.ConnectionLog, conn)
	}
}

func (b *blobBuilder) handleFirstblood(e *Entry, pd *ParsedData, meta *blobMetadata) {
	fb := Entry{
		Time: e.Time,
		Type: e.Type,
		Slot: e.Player1,
	}
	if e.Player1 != nil {
		if ps, ok := meta.slotToPlayerSlot[*e.Player1]; ok {
			fb.PlayerSlot = intPtr(ps)
		}
	}
	if e.Player2 != nil {
		fb.Key = strconv.Itoa(*e.Player2)
	} else {
		fb.Key = "null"
	}
	pd.Objectives = append(pd.Objectives, fb)
}

func (b *blobBuilder) handleAegisEvent(e *Entry, pd *ParsedData, meta *blobMetadata) {
	ae := Entry{
		Time: e.Time,
		Type: e.Type,
		Slot: e.Player1,
	}
	if e.Player1 != nil {
		if ps, ok := meta.slotToPlayerSlot[*e.Player1]; ok {
			ae.PlayerSlot = intPtr(ps)
		}
	}
	pd.Objectives = append(pd.Objectives, ae)
}

func (b *blobBuilder) handleRoshanKill(e *Entry, pd *ParsedData) {
	pd.Objectives = append(pd.Objectives, Entry{
		Time: e.Time,
		Type: e.Type,
		Team: e.Player1,
	})
}

func (b *blobBuilder) handleMinibossKill(e *Entry, pd *ParsedData, meta *blobMetadata) {
	mb := Entry{
		Time: e.Time,
		Type: e.Type,
		Slot: e.Player1,
		Team: e.Value,
	}
	if e.Player1 != nil {
		if ps, ok := meta.slotToPlayerSlot[*e.Player1]; ok {
			mb.PlayerSlot = intPtr(ps)
		}
	}
	pd.Objectives = append(pd.Objectives, mb)
}

func (b *blobBuilder) handleCourierLost(e *Entry, pd *ParsedData, meta *blobMetadata) {
	var team, killer *int
	if e.Player2 == nil {
		team = e.Player1
	} else {
		team = e.Player2
		if e.Player1 != nil && *e.Player1 > -1 {
			if ps, ok := meta.slotToPlayerSlot[*e.Player1]; ok {
				killer = intPtr(ps)
			}
		} else if e.Player1 != nil && *e.Player1 == -1 {
			killer = intPtr(-1)
		}
	}
	pd.Objectives = append(pd.Objectives, Entry{
		Time:   e.Time,
		Type:   e.Type,
		Value:  e.Value,
		Killer: killer,
		Team:   team,
	})
}

func (b *blobBuilder) handleWardPlaced(e *Entry, pd *ParsedData, meta *blobMetadata, isObs bool) {
	slot := e.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[e.Unit]; ok {
			slot = intPtr(s)
		}
	}
	p := getBlobPlayer(pd, slot)
	if p == nil {
		return
	}
	if e.X != nil && e.Y != nil {
		posMap := p.Sen
		if isObs {
			posMap = p.Obs
		}
		if e.Key != "" {
			var coords [2]int
			if err := json.Unmarshal([]byte(e.Key), &coords); err == nil {
				addPosData(posMap, coords[0], coords[1])
			}
		} else {
			addPosData(posMap, roundFloat32(roundCoord(*e.X)), roundFloat32(roundCoord(*e.Y)))
		}
	}
	logEntry := copyForExpand(e, meta)
	if isObs {
		logEntry.Type = "obs_log"
		p.ObsLog = append(p.ObsLog, logEntry)
	} else {
		logEntry.Type = "sen_log"
		p.SenLog = append(p.SenLog, logEntry)
	}
}

func (b *blobBuilder) handleWardLeft(e *Entry, pd *ParsedData, meta *blobMetadata, isObs bool) {
	slot := e.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[e.Unit]; ok {
			slot = intPtr(s)
		}
	}
	p := getBlobPlayer(pd, slot)
	if p == nil {
		return
	}
	logEntry := copyForExpand(e, meta)
	if isObs {
		logEntry.Type = "obs_left_log"
		p.ObsLeftLog = append(p.ObsLeftLog, logEntry)
	} else {
		logEntry.Type = "sen_left_log"
		p.SenLeftLog = append(p.SenLeftLog, logEntry)
	}
}

func (b *blobBuilder) handleNeutralToken(e *Entry, pd *ParsedData, meta *blobMetadata) {
	slot := e.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[e.Unit]; ok {
			slot = intPtr(s)
		}
	}
	if p := getBlobPlayer(pd, slot); p != nil {
		p.NeutralTokensLog = append(p.NeutralTokensLog, map[string]any{
			"time": e.Time,
			"key":  e.Key,
		})
	}
}

func (b *blobBuilder) handleNeutralItemHistory(e *Entry, pd *ParsedData, meta *blobMetadata) {
	slot := e.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[e.Unit]; ok {
			slot = intPtr(s)
		}
	}
	p := getBlobPlayer(pd, slot)
	if p == nil {
		return
	}
	itemName := strings.ReplaceAll(camelToSnakeWithLeading(e.Key), "__", "_")
	itemName = strings.TrimPrefix(itemName, "_")
	if itemName == "enhancement_timelss" {
		itemName = "enhancement_timeless"
	}
	var existing map[string]any
	for _, obj := range p.NeutralItemHistory {
		if t, ok := obj["time"].(int); ok && t == e.Time {
			existing = obj
			break
		}
	}
	if existing == nil {
		existing = map[string]any{"time": e.Time}
		p.NeutralItemHistory = append(p.NeutralItemHistory, existing)
	}
	if e.IsNeutralActiveDrop != nil && *e.IsNeutralActiveDrop {
		existing["item_neutral"] = itemName
	}
	if e.IsNeutralPassiveDrop != nil && *e.IsNeutralPassiveDrop {
		existing["item_neutral_enhancement"] = itemName
	}
}

func (b *blobBuilder) handleInterval(e *Entry, pd *ParsedData, meta *blobMetadata) {
	if e.Time >= 0 {
		p := getBlobPlayer(pd, e.Slot)
		if p != nil {
			p.Stuns = e.Stuns
			lsKey := "null"
			if e.LifeState != nil {
				lsKey = strconv.Itoa(*e.LifeState)
			}
			p.LifeState[lsKey]++
			p.ObsPlaced = e.ObsPlaced
			p.SenPlaced = e.SenPlaced
			p.CreepsStacked = e.CreepsStacked
			p.CampsStacked = e.CampsStacked
			p.RunePickups = e.RunePickups
			p.Randomed = e.Randomed
			p.Repicked = e.Repicked
			p.PredVict = e.PredVict
			p.FirstbloodClaimed = e.FirstbloodClaimed
			p.TeamfightParticipation = e.TeamfightPartic
			p.TowersKilled = e.TowersKilled
			p.RoshansKilled = e.RoshansKilled
			p.ObserversPlaced = e.ObserversPlaced
		}
		if e.Time%60 == 0 && e.Slot != nil {
			minuteIdx := e.Time / 60
			slot := *e.Slot
			healCum := b.heroHealingCumBySlot[slot]
			if hm := b.heroHealingMinuteBySlot[slot]; hm != nil {
				healCum += hm[minuteIdx]
			}
			b.heroHealingCumBySlot[slot] = healCum
			if p != nil {
				p.Times = append(p.Times, e.Time)
				p.GoldT = append(p.GoldT, derefInt(e.Gold))
				p.XPT = append(p.XPT, derefInt(e.XP))
				p.LHT = append(p.LHT, derefInt(e.LH))
				p.DNT = append(p.DNT, derefInt(e.Denies))
				if e.Networth != nil {
					p.NetworthT = append(p.NetworthT, *e.Networth)
				}
				if e.CampsStacked != nil {
					p.CampsStackedT = append(p.CampsStackedT, *e.CampsStacked)
				}
				if e.TowerDamage != nil {
					p.TowerDamageT = append(p.TowerDamageT, *e.TowerDamage)
				}
				if e.HeroDamage != nil {
					p.HeroDamageT = append(p.HeroDamageT, *e.HeroDamage)
				}
				p.HeroHealingT = append(p.HeroHealingT, healCum)
			}
		}
	}
	if e.Time <= 600 && e.X != nil && e.Y != nil {
		if p := getBlobPlayer(pd, e.Slot); p != nil {
			rx, ry := *e.X, *e.Y
			if e.Time >= 0 {
				rx = roundCoord(rx)
				ry = roundCoord(ry)
			}
			addPosData(p.LanePos, roundFloat32(rx), roundFloat32(ry))
		}
	}
}

func populateTeamfights(entries []Entry, teamfights []*Teamfight, reincarnationDeaths map[int]struct{}, meta *blobMetadata) {
	if len(teamfights) == 0 {
		return
	}
	minStart := math.MaxInt
	maxEnd := math.MinInt
	for _, tf := range teamfights {
		if tf.Start < minStart {
			minStart = tf.Start
		}
		if tf.End != nil && *tf.End > maxEnd {
			maxEnd = *tf.End
		}
	}

	intervalState := make(map[int][10]*Entry)
	for i := range entries {
		e := &entries[i]
		if e.Type == "interval" && e.Time >= 0 && e.Time >= minStart && e.Time <= maxEnd && isInAnyTeamfight(e.Time, teamfights) {
			slot := e.Slot
			if slot == nil {
				if s, ok := meta.heroToSlot[e.Unit]; ok {
					slot = intPtr(s)
				}
			}
			if slot != nil && *slot >= 0 && *slot < 10 {
				arr := intervalState[e.Time]
				arr[*slot] = e
				intervalState[e.Time] = arr
			}
		}
	}

	for _, tf := range teamfights {
		if tf.End == nil {
			continue
		}
		startSlots, hasStart := intervalState[tf.Start]
		endSlots, hasEnd := intervalState[*tf.End]
		if hasStart && hasEnd {
			for i := 0; i < 10; i++ {
				if startSlots[i] != nil && endSlots[i] != nil {
					tf.Players[i].XPStart = startSlots[i].XP
					tf.Players[i].XPEnd = endSlots[i].XP
				}
			}
		}
	}

	for idx := range entries {
		e := &entries[idx]
		if e.Time < minStart || e.Time > maxEnd {
			continue
		}
		switch e.Type {
		case "DOTA_COMBATLOG_DEATH":
			if e.TargetHero == nil || !*e.TargetHero || (e.TargetIllusion != nil && *e.TargetIllusion) {
				continue
			}
			if reincarnationDeaths != nil {
				if _, isReinc := reincarnationDeaths[idx]; isReinc {
					continue
				}
			}
			key := computeIllusionString(e.TargetName, e.TargetIllusion)
			if e.AttackerName != "" && e.AttackerName == key && (e.AttackerIllusion == nil || !*e.AttackerIllusion) {
				continue
			}
			killerSlot := e.Slot
			if killerSlot == nil {
				if ks, ok := meta.heroToSlot[e.SourceName]; ok {
					killerSlot = intPtr(ks)
				}
			}
			victimSlot, hasVictim := meta.heroToSlot[key]
			var intervalEntry *Entry
			if hasVictim && victimSlot >= 0 && victimSlot < 10 {
				if arr, ok := intervalState[e.Time]; ok {
					intervalEntry = arr[victimSlot]
				}
			}
			for _, tf := range teamfights {
				if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
					if killerSlot != nil && *killerSlot >= 0 && *killerSlot < 10 {
						tf.Players[*killerSlot].Killed[key]++
					}
					if intervalEntry != nil && intervalEntry.X != nil && intervalEntry.Y != nil {
						rx := roundFloat32(roundCoord(*intervalEntry.X))
						ry := roundFloat32(roundCoord(*intervalEntry.Y))
						addPosData(tf.Players[victimSlot].DeathsPos, rx, ry)
						tf.Players[victimSlot].Deaths++
					}
				}
			}
		case "DOTA_COMBATLOG_BUYBACK":
			if e.Value != nil && *e.Value >= 0 && *e.Value < 10 {
				for _, tf := range teamfights {
					if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
						tf.Players[*e.Value].Buybacks++
					}
				}
			}
		case "DOTA_COMBATLOG_DAMAGE":
			if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) && e.Value != nil {
				slot := e.Slot
				if slot == nil {
					if s, ok := meta.heroToSlot[e.SourceName]; ok {
						slot = intPtr(s)
					}
				}
				if slot != nil && *slot >= 0 && *slot < 10 {
					for _, tf := range teamfights {
						if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
							tf.Players[*slot].Damage += *e.Value
						}
					}
				}
			}
		case "DOTA_COMBATLOG_HEAL":
			if e.TargetHero != nil && *e.TargetHero && (e.TargetIllusion == nil || !*e.TargetIllusion) && e.Value != nil {
				slot := e.Slot
				if slot == nil {
					if s, ok := meta.heroToSlot[e.SourceName]; ok {
						slot = intPtr(s)
					}
				}
				if slot != nil && *slot >= 0 && *slot < 10 {
					for _, tf := range teamfights {
						if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
							tf.Players[*slot].Healing += *e.Value
						}
					}
				}
			}
		case "DOTA_COMBATLOG_GOLD":
			if slot, ok := meta.heroToSlot[e.TargetName]; ok && slot >= 0 && slot < 10 && e.Value != nil {
				for _, tf := range teamfights {
					if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
						tf.Players[slot].GoldDelta += *e.Value
					}
				}
			}
		case "DOTA_COMBATLOG_XP":
			if slot, ok := meta.heroToSlot[e.TargetName]; ok && slot >= 0 && slot < 10 && e.Value != nil {
				for _, tf := range teamfights {
					if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
						tf.Players[slot].XPDelta += *e.Value
					}
				}
			}
		case "DOTA_COMBATLOG_ABILITY":
			if slot, ok := meta.heroToSlot[e.AttackerName]; ok {
				if pslot, ok := meta.slotToPlayerSlot[slot]; ok {
					cSlot := pslot % (128 - 5)
					if cSlot >= 0 && cSlot < 10 {
						abKey := translateMapKey(e.Inflictor)
						for _, tf := range teamfights {
							if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
								tf.Players[cSlot].AbilityUses[abKey]++
							}
						}
					}
				}
			}
		case "DOTA_COMBATLOG_ITEM":
			if slot, ok := meta.heroToSlot[e.AttackerName]; ok {
				if pslot, ok := meta.slotToPlayerSlot[slot]; ok {
					cSlot := pslot % (128 - 5)
					if cSlot >= 0 && cSlot < 10 {
						itemKey := translateMapKey(e.Inflictor)
						for _, tf := range teamfights {
							if tf.End != nil && e.Time >= tf.Start && e.Time <= *tf.End {
								tf.Players[cSlot].ItemUses[itemKey]++
							}
						}
					}
				}
			}
		}
	}
}

func isInAnyTeamfight(t int, teamfights []*Teamfight) bool {
	for _, tf := range teamfights {
		if tf.End != nil && t >= tf.Start && t <= *tf.End {
			return true
		}
	}
	return false
}

func copyForExpand(e *Entry, meta *blobMetadata) Entry {
	cp := *e
	if cp.X != nil {
		rx := roundCoord(*cp.X)
		cp.X = &rx
	}
	if cp.Y != nil {
		ry := roundCoord(*cp.Y)
		cp.Y = &ry
	}
	if cp.Z != nil {
		rz := roundCoord(*cp.Z)
		cp.Z = &rz
	}
	if cp.Key == "" && cp.X != nil && cp.Y != nil {
		cp.Key = "[" + strconv.Itoa(roundFloat32(*cp.X)) + "," + strconv.Itoa(roundFloat32(*cp.Y)) + "]"
	}
	slot := cp.Slot
	if slot == nil {
		if s, ok := meta.heroToSlot[cp.Unit]; ok {
			slot = intPtr(s)
		}
	}
	cp.Slot = slot
	if slot != nil {
		if ps, ok := meta.slotToPlayerSlot[*slot]; ok {
			cp.PlayerSlot = intPtr(ps)
		}
	}
	return cp
}

func getBlobPlayer(pd *ParsedData, slot *int) *PlayerData {
	if slot == nil || *slot < 0 || *slot >= len(pd.Players) {
		return nil
	}
	return pd.Players[*slot]
}

func addPosData(target map[string]map[string]int, x, y int) {
	addNestedMapInt(target, strconv.Itoa(x), strconv.Itoa(y), 1)
}

func addNestedMapInt(m map[string]map[string]int, outer, inner string, delta int) {
	sub := m[outer]
	if sub == nil {
		sub = make(map[string]int, 4)
		m[outer] = sub
	}
	sub[inner] += delta
}

func minuteBucket(t int) int {
	b := int(math.Ceil(float64(t) / 60.0))
	if b < 0 {
		return 0
	}
	return b
}

func isRadiantSlot(pslot int) bool {
	return pslot < 128
}

func roundCoord(v float32) float32 {
	return float32(math.Round(float64(v)*10.0) / 10.0)
}

func translateString(input string) string {
	if input == "" || input == "dota_unknown" {
		return ""
	}
	return strings.TrimPrefix(input, "item_")
}

func translateMapKey(input string) string {
	s := translateString(input)
	if s == "" {
		return "null"
	}
	return s
}

func computeIllusionString(input string, isIllusion *bool) string {
	if isIllusion != nil && *isIllusion {
		return "illusion_" + input
	}
	if input == "" {
		return "null"
	}
	return input
}

func camelToSnakeWithLeading(s string) string {
	var sb strings.Builder
	sb.Grow(len(s) + 8)
	for _, r := range s {
		if unicode.IsUpper(r) {
			sb.WriteByte('_')
			sb.WriteRune(unicode.ToLower(r))
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
