package parser

import (
	"math"
	"strconv"
)

// appendEntryJSON serializes e directly into dst without reflection or per-entry
// heap allocations, matching Go's encoding/json and Java Gson field-for-field.
func appendEntryJSON(dst []byte, e *Entry) []byte {
	dst = append(dst, `{"time":`...)
	dst = strconv.AppendInt(dst, int64(e.Time), 10)

	if e.Type != "" {
		dst = appendJSONStringField(dst, "type", e.Type)
	}
	if e.Team != nil {
		dst = appendJSONIntField(dst, "team", *e.Team)
	}
	if e.Unit != "" {
		dst = appendJSONStringField(dst, "unit", e.Unit)
	}
	if e.Key != "" {
		dst = appendJSONStringField(dst, "key", e.Key)
	}
	if e.Value != nil {
		dst = appendJSONIntField(dst, "value", *e.Value)
	}
	if e.FloatValue != nil {
		dst = appendJSONFloatField(dst, "floatValue", *e.FloatValue)
	}
	if e.BooleanValue != nil {
		dst = appendJSONBoolField(dst, "booleanValue", *e.BooleanValue)
	}
	if e.Slot != nil {
		dst = appendJSONIntField(dst, "slot", *e.Slot)
	}
	if e.PlayerSlot != nil {
		dst = appendJSONIntField(dst, "player_slot", *e.PlayerSlot)
	}
	if e.Player1 != nil {
		dst = appendJSONIntField(dst, "player1", *e.Player1)
	}
	if e.Player2 != nil {
		dst = appendJSONIntField(dst, "player2", *e.Player2)
	}
	if e.AttackerName != "" {
		dst = appendJSONStringField(dst, "attackername", e.AttackerName)
	}
	if e.TargetName != "" {
		dst = appendJSONStringField(dst, "targetname", e.TargetName)
	}
	if e.SourceName != "" {
		dst = appendJSONStringField(dst, "sourcename", e.SourceName)
	}
	if e.TargetSourceName != "" {
		dst = appendJSONStringField(dst, "targetsourcename", e.TargetSourceName)
	}
	if e.AttackerHero != nil {
		dst = appendJSONBoolField(dst, "attackerhero", *e.AttackerHero)
	}
	if e.TargetHero != nil {
		dst = appendJSONBoolField(dst, "targethero", *e.TargetHero)
	}
	if e.AttackerIllusion != nil {
		dst = appendJSONBoolField(dst, "attackerillusion", *e.AttackerIllusion)
	}
	if e.TargetIllusion != nil {
		dst = appendJSONBoolField(dst, "targetillusion", *e.TargetIllusion)
	}
	if e.AbilityLevel != nil {
		dst = appendJSONIntField(dst, "abilitylevel", *e.AbilityLevel)
	}
	if e.Inflictor != "" {
		dst = appendJSONStringField(dst, "inflictor", e.Inflictor)
	}
	if e.GoldReason != nil {
		dst = appendJSONIntField(dst, "gold_reason", *e.GoldReason)
	}
	if e.XPReason != nil {
		dst = appendJSONIntField(dst, "xp_reason", *e.XPReason)
	}
	if e.ValueName != "" {
		dst = appendJSONStringField(dst, "valuename", e.ValueName)
	}
	if e.Gold != nil {
		dst = appendJSONIntField(dst, "gold", *e.Gold)
	}
	if e.TowerDamage != nil {
		dst = appendJSONIntField(dst, "tower_damage", *e.TowerDamage)
	}
	if e.LH != nil {
		dst = appendJSONIntField(dst, "lh", *e.LH)
	}
	if e.XP != nil {
		dst = appendJSONIntField(dst, "xp", *e.XP)
	}
	if e.X != nil {
		dst = appendJSONFloatField(dst, "x", *e.X)
	}
	if e.Y != nil {
		dst = appendJSONFloatField(dst, "y", *e.Y)
	}
	if e.Z != nil {
		dst = appendJSONFloatField(dst, "z", *e.Z)
	}
	if e.Stuns != nil {
		dst = appendJSONFloatField(dst, "stuns", *e.Stuns)
	}
	if e.HeroID != nil {
		dst = appendJSONIntField(dst, "hero_id", *e.HeroID)
	}
	if e.Variant != nil {
		dst = appendJSONIntField(dst, "variant", *e.Variant)
	}
	if e.FacetHeroID != nil {
		dst = appendJSONIntField(dst, "facet_hero_id", *e.FacetHeroID)
	}
	if e.ItemSlot != nil {
		dst = appendJSONIntField(dst, "itemslot", *e.ItemSlot)
	}
	if e.Charges != nil {
		dst = appendJSONIntField(dst, "charges", *e.Charges)
	}
	if e.SecondaryCharges != nil {
		dst = appendJSONIntField(dst, "secondary_charges", *e.SecondaryCharges)
	}
	if e.LifeState != nil {
		dst = appendJSONIntField(dst, "life_state", *e.LifeState)
	}
	if e.Level != nil {
		dst = appendJSONIntField(dst, "level", *e.Level)
	}
	if e.Kills != nil {
		dst = appendJSONIntField(dst, "kills", *e.Kills)
	}
	if e.Deaths != nil {
		dst = appendJSONIntField(dst, "deaths", *e.Deaths)
	}
	if e.Assists != nil {
		dst = appendJSONIntField(dst, "assists", *e.Assists)
	}
	if e.Denies != nil {
		dst = appendJSONIntField(dst, "denies", *e.Denies)
	}
	if e.EntityLeft != nil {
		dst = appendJSONBoolField(dst, "entityleft", *e.EntityLeft)
	}
	if e.EHandle != nil {
		dst = appendJSONIntField(dst, "ehandle", *e.EHandle)
	}
	if e.IsNeutralActiveDrop != nil {
		dst = appendJSONBoolField(dst, "isNeutralActiveDrop", *e.IsNeutralActiveDrop)
	}
	if e.IsNeutralPassiveDrop != nil {
		dst = appendJSONBoolField(dst, "isNeutralPassiveDrop", *e.IsNeutralPassiveDrop)
	}
	if e.ObsPlaced != nil {
		dst = appendJSONIntField(dst, "obs_placed", *e.ObsPlaced)
	}
	if e.SenPlaced != nil {
		dst = appendJSONIntField(dst, "sen_placed", *e.SenPlaced)
	}
	if e.CreepsStacked != nil {
		dst = appendJSONIntField(dst, "creeps_stacked", *e.CreepsStacked)
	}
	if e.CampsStacked != nil {
		dst = appendJSONIntField(dst, "camps_stacked", *e.CampsStacked)
	}
	if e.RunePickups != nil {
		dst = appendJSONIntField(dst, "rune_pickups", *e.RunePickups)
	}
	if e.Repicked != nil {
		dst = appendJSONBoolField(dst, "repicked", *e.Repicked)
	}
	if e.Randomed != nil {
		dst = appendJSONBoolField(dst, "randomed", *e.Randomed)
	}
	if e.PredVict != nil {
		dst = appendJSONBoolField(dst, "pred_vict", *e.PredVict)
	}
	if e.StunDuration != nil {
		dst = appendJSONFloatField(dst, "stun_duration", *e.StunDuration)
	}
	if e.SlowDuration != nil {
		dst = appendJSONFloatField(dst, "slow_duration", *e.SlowDuration)
	}
	if e.TrackedDeath != nil {
		dst = appendJSONBoolField(dst, "tracked_death", *e.TrackedDeath)
	}
	if e.GreevilsGreedStack != nil {
		dst = appendJSONIntField(dst, "greevils_greed_stack", *e.GreevilsGreedStack)
	}
	if e.TrackedSourceName != "" {
		dst = appendJSONStringField(dst, "tracked_sourcename", e.TrackedSourceName)
	}
	if e.FirstbloodClaimed != nil {
		dst = appendJSONIntField(dst, "firstblood_claimed", *e.FirstbloodClaimed)
	}
	if e.TeamfightPartic != nil {
		dst = appendJSONFloatField(dst, "teamfight_participation", *e.TeamfightPartic)
	}
	if e.TowersKilled != nil {
		dst = appendJSONIntField(dst, "towers_killed", *e.TowersKilled)
	}
	if e.RoshansKilled != nil {
		dst = appendJSONIntField(dst, "roshans_killed", *e.RoshansKilled)
	}
	if e.ObserversPlaced != nil {
		dst = appendJSONIntField(dst, "observers_placed", *e.ObserversPlaced)
	}
	if e.DraftOrder != nil {
		dst = appendJSONIntField(dst, "draft_order", *e.DraftOrder)
	}
	if e.Pick != nil {
		dst = appendJSONBoolField(dst, "pick", *e.Pick)
	}
	if e.DraftActiveTeam != nil {
		dst = appendJSONIntField(dst, "draft_active_team", *e.DraftActiveTeam)
	}
	if e.DraftExtime0 != nil {
		dst = appendJSONIntField(dst, "draft_extime0", *e.DraftExtime0)
	}
	if e.DraftExtime1 != nil {
		dst = appendJSONIntField(dst, "draft_extime1", *e.DraftExtime1)
	}
	if e.Networth != nil {
		dst = appendJSONIntField(dst, "networth", *e.Networth)
	}
	if e.HeroDamage != nil {
		dst = appendJSONIntField(dst, "hero_damage", *e.HeroDamage)
	}
	if e.Stage != nil {
		dst = appendJSONIntField(dst, "stage", *e.Stage)
	}
	if e.PosData != nil {
		dst = appendJSONBoolField(dst, "posData", *e.PosData)
	}
	if e.Max != nil {
		dst = appendJSONBoolField(dst, "max", *e.Max)
	}
	if e.Interval != nil {
		dst = appendJSONBoolField(dst, "interval", *e.Interval)
	}
	if e.Event != "" {
		dst = appendJSONStringField(dst, "event", e.Event)
	}
	if e.Killer != nil {
		dst = appendJSONIntField(dst, "killer", *e.Killer)
	}
	if e.Smoke != nil {
		dst = appendJSONBoolField(dst, "smoke", *e.Smoke)
	}
	if e.Ambiguous != nil {
		dst = appendJSONBoolField(dst, "ambiguous", *e.Ambiguous)
	}
	if e.Tick != nil {
		dst = appendJSONIntField(dst, "tick", *e.Tick)
	}
	if len(e.AssistSlots) > 0 {
		dst = append(dst, `,"assist_slots":[`...)
		for i, s := range e.AssistSlots {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = strconv.AppendInt(dst, int64(s), 10)
		}
		dst = append(dst, ']')
	}
	if e.GoldLost != nil {
		dst = appendJSONIntField(dst, "gold_lost", *e.GoldLost)
	}
	if e.GoldFed != nil {
		dst = appendJSONIntField(dst, "gold_fed", *e.GoldFed)
	}
	if e.GoldFedShared != nil {
		dst = appendJSONBoolField(dst, "gold_fed_shared", *e.GoldFedShared)
	}
	if e.TimeDead != nil {
		dst = appendJSONIntField(dst, "time_dead", *e.TimeDead)
	}

	dst = append(dst, "}\n"...)
	return dst
}

func appendJSONIntField(dst []byte, key string, val int) []byte {
	dst = append(dst, `,"`...)
	dst = append(dst, key...)
	dst = append(dst, `":`...)
	return strconv.AppendInt(dst, int64(val), 10)
}

func appendJSONBoolField(dst []byte, key string, val bool) []byte {
	dst = append(dst, `,"`...)
	dst = append(dst, key...)
	if val {
		return append(dst, `":true`...)
	}
	return append(dst, `":false`...)
}

func appendJSONFloatField(dst []byte, key string, val float32) []byte {
	if math.IsNaN(float64(val)) || math.IsInf(float64(val), 0) {
		return dst
	}
	dst = append(dst, `,"`...)
	dst = append(dst, key...)
	dst = append(dst, `":`...)
	return strconv.AppendFloat(dst, float64(val), 'g', -1, 32)
}

func appendJSONStringField(dst []byte, key, val string) []byte {
	dst = append(dst, `,"`...)
	dst = append(dst, key...)
	dst = append(dst, `":"`...)
	dst = appendEscapedJSONString(dst, val)
	return append(dst, '"')
}

const hexDigits = "0123456789abcdef"

func appendEscapedJSONString(dst []byte, s string) []byte {
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c != '"' && c != '\\' {
			continue
		}
		if start < i {
			dst = append(dst, s[start:i]...)
		}
		switch c {
		case '"':
			dst = append(dst, '\\', '"')
		case '\\':
			dst = append(dst, '\\', '\\')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\r':
			dst = append(dst, '\\', 'r')
		case '\t':
			dst = append(dst, '\\', 't')
		case '\b':
			dst = append(dst, '\\', 'b')
		case '\f':
			dst = append(dst, '\\', 'f')
		default:
			dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0x0F])
		}
		start = i + 1
	}
	if start < len(s) {
		dst = append(dst, s[start:]...)
	}
	return dst
}
