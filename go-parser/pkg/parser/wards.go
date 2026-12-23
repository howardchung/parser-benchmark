package parser

import (
	"github.com/dotabuff/manta"
	"github.com/dotabuff/manta/dota"
)

const (
	wardClassObs = "CDOTA_NPC_Observer_Ward"
	wardClassSen = "CDOTA_NPC_Observer_Ward_TrueSight"

	wardTargetObs = "npc_dota_observer_wards"
	wardTargetSen = "npc_dota_sentry_wards"
)

// WardCallbacks mirrors Clarity's OnWardPlaced, OnWardKilled, OnWardExpired events.
type WardCallbacks struct {
	OnPlaced  func(e *manta.Entity)
	OnKilled  func(e *manta.Entity, killer string)
	OnExpired func(e *manta.Entity)
}

// WardTracker ports opendota.processors.warding.Wards to dotabuff/manta.
type WardTracker struct {
	currentLifeState map[int32]int32
	killersByTarget  map[string][]string
	pending          []*manta.Entity
	callbacks        WardCallbacks
}

func NewWardTracker(cb WardCallbacks) *WardTracker {
	return &WardTracker{
		currentLifeState: make(map[int32]int32, 32),
		killersByTarget: map[string][]string{
			wardTargetObs: make([]string, 0, 8),
			wardTargetSen: make([]string, 0, 8),
		},
		pending:   make([]*manta.Entity, 0, 8),
		callbacks: cb,
	}
}

func isWardClass(name string) bool {
	return name == wardClassObs || name == wardClassSen
}

func wardTargetNameForClass(className string) string {
	if className == wardClassObs {
		return wardTargetObs
	}
	return wardTargetSen
}

func (w *WardTracker) OnEntity(e *manta.Entity, op manta.EntityOp) {
	if !isWardClass(e.GetClassName()) {
		return
	}
	if op.Flag(manta.EntityOpCreated) {
		delete(w.currentLifeState, e.GetIndex())
		w.processLifeStateChange(e)
		return
	}
	if op.Flag(manta.EntityOpDeleted) {
		delete(w.currentLifeState, e.GetIndex())
		return
	}
	if op.Flag(manta.EntityOpUpdated) {
		// Queue for tick-end evaluation so combat log deaths in the same tick
		// are observed before attributing a ward kill vs expiry.
		w.pending = append(w.pending, e)
	}
}

func (w *WardTracker) OnCombatLogEntry(typ dota.DOTA_COMBATLOG_TYPES, targetName, damageSourceName string) {
	if typ != dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_DEATH {
		return
	}
	if targetName != wardTargetObs && targetName != wardTargetSen {
		return
	}
	if damageSourceName != "" {
		w.killersByTarget[targetName] = append(w.killersByTarget[targetName], damageSourceName)
	}
}

func (w *WardTracker) FlushTick() {
	if len(w.pending) == 0 {
		return
	}
	for _, e := range w.pending {
		w.processLifeStateChange(e)
	}
	clear(w.pending)
	w.pending = w.pending[:0]
}

func (w *WardTracker) processLifeStateChange(e *manta.Entity) {
	newState, ok := getEntityInt32(e, "m_lifeState")
	if !ok {
		return
	}
	idx := e.GetIndex()
	oldState, exists := w.currentLifeState[idx]
	if !exists {
		oldState = 2
	}
	if oldState != newState {
		switch newState {
		case 0:
			if w.callbacks.OnPlaced != nil {
				w.callbacks.OnPlaced(e)
			}
		case 1:
			targetName := wardTargetNameForClass(e.GetClassName())
			queue := w.killersByTarget[targetName]
			if len(queue) > 0 {
				killer := queue[0]
				w.killersByTarget[targetName] = queue[1:]
				if w.callbacks.OnKilled != nil {
					w.callbacks.OnKilled(e, killer)
				}
			} else if w.callbacks.OnExpired != nil {
				w.callbacks.OnExpired(e)
			}
		}
	}
	w.currentLifeState[idx] = newState
}
