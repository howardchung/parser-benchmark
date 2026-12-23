package parser

import (
	"strings"

	"github.com/dotabuff/manta/dota"
)

const greevilsGreedWindow = 40

// GreevilsGreedVisitor ports opendota.combatlogvisitors.GreevilsGreedVisitor.
type GreevilsGreedVisitor struct {
	learned        bool
	lastHitTimings map[int]struct{}
	nameToSlot     map[string]int
}

func NewGreevilsGreedVisitor(nameToSlot map[string]int) *GreevilsGreedVisitor {
	return &GreevilsGreedVisitor{
		lastHitTimings: make(map[int]struct{}),
		nameToSlot:     nameToSlot,
	}
}

func (v *GreevilsGreedVisitor) Visit(
	t int,
	typ dota.DOTA_COMBATLOG_TYPES,
	attackerName, targetName, inflictorName string,
	isAttackerIllusion bool,
) *int {
	if typ == dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_MODIFIER_ADD &&
		attackerName == "npc_dota_hero_alchemist" &&
		inflictorName == "modifier_alchemist_goblins_greed" &&
		!isAttackerIllusion {
		v.learned = true
	}

	if v.learned &&
		typ == dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_DEATH &&
		attackerName == "npc_dota_hero_alchemist" &&
		!isAttackerIllusion {
		if v.isDeny(targetName) {
			return nil
		}
		for lhTiming := range v.lastHitTimings {
			if lhTiming+greevilsGreedWindow < t {
				delete(v.lastHitTimings, lhTiming)
			}
		}
		currentStack := len(v.lastHitTimings)
		v.lastHitTimings[t] = struct{}{}
		return intPtr(currentStack)
	}
	return nil
}

func (v *GreevilsGreedVisitor) isDeny(targetName string) bool {
	slot, ok := v.nameToSlot["npc_dota_hero_alchemist"]
	if !ok {
		return false
	}
	creepAllied := "badguys"
	if slot < 5 {
		creepAllied = "goodguys"
	}
	return strings.Contains(targetName, creepAllied)
}

// TrackStatus holds Bounty Hunter Track attribution on hero death.
type TrackStatus struct {
	Inflictor string
	Tracked   bool
}

const bhTrackModifier = "modifier_bounty_hunter_track"

// TrackVisitor ports opendota.combatlogvisitors.TrackVisitor.
type TrackVisitor struct {
	status map[string]TrackStatus
}

func NewTrackVisitor() *TrackVisitor {
	return &TrackVisitor{
		status: make(map[string]TrackStatus),
	}
}

func (v *TrackVisitor) Visit(
	typ dota.DOTA_COMBATLOG_TYPES,
	attackerName, targetName, inflictorName string,
) *TrackStatus {
	switch typ {
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_MODIFIER_ADD:
		if inflictorName == bhTrackModifier {
			v.status[targetName] = TrackStatus{Inflictor: attackerName, Tracked: true}
		}
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_MODIFIER_REMOVE:
		if inflictorName == bhTrackModifier {
			delete(v.status, targetName)
		}
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_DEATH:
		if st, ok := v.status[targetName]; ok && st.Tracked {
			res := st
			return &res
		}
	}
	return nil
}
