package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/dotabuff/manta"
	"github.com/dotabuff/manta/dota"
)

const (
	numPlayers      = 10
	invalidHandle   = 0xFFFFFF
	defaultMaxPings = 10000
	intervalSeconds = 1
)

// Precomputed indexed entity property names to avoid per-tick fmt.Sprintf allocations.
var (
	propPlayerTeam            [32]string
	propTeamSlot              [32]string
	propPlayerSteamID         [32]string
	propSelectedHeroID        [32]string
	propSelectedHeroHandle    [32]string
	propSelectedHeroVariant   [32]string
	propHasRepicked           [32]string
	propHasRandomed           [32]string
	propHasPredictedVictory   [32]string
	propFirstBloodClaimed     [32]string
	propTeamFightPartic       [32]string
	propLevel                 [32]string
	propKills                 [32]string
	propDeaths                [32]string
	propAssists               [32]string
	propBadgeXP               [32]string
	propDenyCount             [16]string
	propObsPlaced             [16]string
	propSenPlaced             [16]string
	propCreepsStacked         [16]string
	propCampsStacked          [16]string
	propRunePickups           [16]string
	propTowerKills            [16]string
	propRoshanKills           [16]string
	propNetWorth              [16]string
	propHeroDamage            [16]string
	propTotalEarnedGold       [16]string
	propLastHitCount          [16]string
	propTotalEarnedXP         [16]string
	propStuns                 [16]string
	propTowerDamage           [16]string
	propHeroItems             [16]string
	propHeroAbilities         [32]string
	propHeroVecAbilities      [32]string
	propBannedHeroes          [14]string
	propSelectedDraftHeroes   [10]string
	strIndex                  [32]string
)

func init() {
	for i := 0; i < 32; i++ {
		idx := fmt.Sprintf("%04d", i)
		strIndex[i] = strconv.Itoa(i)
		propPlayerTeam[i] = "m_vecPlayerData." + idx + ".m_iPlayerTeam"
		propTeamSlot[i] = "m_vecPlayerTeamData." + idx + ".m_iTeamSlot"
		propPlayerSteamID[i] = "m_vecPlayerData." + idx + ".m_iPlayerSteamID"
		propSelectedHeroID[i] = "m_vecPlayerTeamData." + idx + ".m_nSelectedHeroID"
		propSelectedHeroHandle[i] = "m_vecPlayerTeamData." + idx + ".m_hSelectedHero"
		propSelectedHeroVariant[i] = "m_vecPlayerTeamData." + idx + ".m_nSelectedHeroVariant"
		propHasRepicked[i] = "m_vecPlayerTeamData." + idx + ".m_bHasRepicked"
		propHasRandomed[i] = "m_vecPlayerTeamData." + idx + ".m_bHasRandomed"
		propHasPredictedVictory[i] = "m_vecPlayerTeamData." + idx + ".m_bHasPredictedVictory"
		propFirstBloodClaimed[i] = "m_vecPlayerTeamData." + idx + ".m_iFirstBloodClaimed"
		propTeamFightPartic[i] = "m_vecPlayerTeamData." + idx + ".m_flTeamFightParticipation"
		propLevel[i] = "m_vecPlayerTeamData." + idx + ".m_iLevel"
		propKills[i] = "m_vecPlayerTeamData." + idx + ".m_iKills"
		propDeaths[i] = "m_vecPlayerTeamData." + idx + ".m_iDeaths"
		propAssists[i] = "m_vecPlayerTeamData." + idx + ".m_iAssists"
		propBadgeXP[i] = "m_vecPlayerTeamData." + idx + ".m_unSelectedHeroBadgeXP"
		propHeroAbilities[i] = "m_hAbilities." + idx
		propHeroVecAbilities[i] = "m_vecAbilities." + idx
	}
	for i := 0; i < 16; i++ {
		idx := fmt.Sprintf("%04d", i)
		propDenyCount[i] = "m_vecDataTeam." + idx + ".m_iDenyCount"
		propObsPlaced[i] = "m_vecDataTeam." + idx + ".m_iObserverWardsPlaced"
		propSenPlaced[i] = "m_vecDataTeam." + idx + ".m_iSentryWardsPlaced"
		propCreepsStacked[i] = "m_vecDataTeam." + idx + ".m_iCreepsStacked"
		propCampsStacked[i] = "m_vecDataTeam." + idx + ".m_iCampsStacked"
		propRunePickups[i] = "m_vecDataTeam." + idx + ".m_iRunePickups"
		propTowerKills[i] = "m_vecDataTeam." + idx + ".m_iTowerKills"
		propRoshanKills[i] = "m_vecDataTeam." + idx + ".m_iRoshanKills"
		propNetWorth[i] = "m_vecDataTeam." + idx + ".m_iNetWorth"
		propHeroDamage[i] = "m_vecDataTeam." + idx + ".m_flHeroDamage"
		propTotalEarnedGold[i] = "m_vecDataTeam." + idx + ".m_iTotalEarnedGold"
		propLastHitCount[i] = "m_vecDataTeam." + idx + ".m_iLastHitCount"
		propTotalEarnedXP[i] = "m_vecDataTeam." + idx + ".m_iTotalEarnedXP"
		propStuns[i] = "m_vecDataTeam." + idx + ".m_fStuns"
		propTowerDamage[i] = "m_vecDataTeam." + idx + ".m_flTowerDamage"
		propHeroItems[i] = "m_hItems." + idx
	}
	for i := 0; i < 14; i++ {
		propBannedHeroes[i] = fmt.Sprintf("m_pGameRules.m_BannedHeroes.%04d", i)
	}
	for i := 0; i < 10; i++ {
		propSelectedDraftHeroes[i] = fmt.Sprintf("m_pGameRules.m_SelectedHeroes.%04d", i)
	}
}

// Options configures replay parsing behavior.
type Options struct {
	// UseBuffer reads the entire replay into memory and uses manta.NewParser
	// (zero-copy slice reader) instead of manta.NewStreamParser.
	UseBuffer bool
	// MaxPings limits emitted ping events (defaults to 10000, matching odota/parser).
	MaxPings int
	// CollectStats tracks per-type counts and timing metadata.
	CollectStats bool
	// Blob aggregates parsed entries via CreateParsedDataBlob and writes a
	// single JSON object instead of line-delimited NDJSON.
	Blob bool
}

// Stats summarizes a completed replay parse run.
type Stats struct {
	Entries       int            `json:"entries"`
	GameBuild     uint32         `json:"game_build"`
	FinalTick     uint32         `json:"final_tick"`
	GameStartTime int            `json:"game_start_time"`
	EpilogueSeen  bool           `json:"epilogue_seen"`
	DurationMs    float64        `json:"duration_ms"`
	TypeCounts    map[string]int `json:"type_counts,omitempty"`
}

// ReplayParser ports opendota.Parse from Clarity (Java) to dotabuff/manta (Go).
type ReplayParser struct {
	mp   *manta.Parser
	out  *bufio.Writer
	opts Options

	gameTime      int
	nextInterval  int
	hasInterval   bool
	validIndices  [numPlayers]int
	initDone      bool
	gameStartTime int
	postGame      bool
	epilogue      bool

	nameToSlot           map[string]int
	abilitiesTracking    map[string]map[string]int
	abilitiesTrackEmpty  bool
	combatLogNamesByUnit map[string][2]string
	slotToPlayerSlot     map[int]int
	steamIDToPlayerSlot  map[uint64]int
	cosmeticsMap         map[int]int
	dotaPlusXPMap        map[int]int

	greevilsVisitor      *GreevilsGreedVisitor
	trackVisitor         *TrackVisitor
	wardTracker          *WardTracker
	startingItemsWritten [numPlayers]bool

	pingCount int
	logBuffer []Entry

	// Draft tracking
	draftOrderProcessed     [24]bool
	draftOrder              int
	draftStartTimeProcessed bool
	dotaPlusProcessed       bool

	// Pause tracking
	wasPaused          bool
	pauseStartTick     int
	pauseStartGameTime int

	// Tick boundary & assist counters
	lastTick    uint32
	hasLastTick bool
	lastAssists [numPlayers]*int
	lastDeaths  [numPlayers]*int
	lastKills   [numPlayers]*int

	// Singleton entities
	gameRulesProxy *manta.Entity
	playerResource *manta.Entity
	dataDire       *manta.Entity
	dataRadiant    *manta.Entity
	prDirty        bool

	// Output statistics & error latch
	stats        Stats
	writeErr     error
	jsonBuf      []byte
	finalEntries []Entry
	entryCount   int
}

// ParseReader parses a Source 2 Dota 2 replay (.dem, .dem.bz2, or .dem.zst) from r
// and writes odota/parser-compatible line-delimited JSON (NDJSON) to w.
func ParseReader(r io.Reader, w io.Writer, opts Options) (*Stats, error) {
	start := time.Now()

	decompressed, cleanup, err := WrapDecompression(r)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var mp *manta.Parser
	if opts.UseBuffer {
		buf, err := io.ReadAll(decompressed)
		if err != nil {
			return nil, fmt.Errorf("read replay buffer: %w", err)
		}
		mp, err = manta.NewParser(buf)
		if err != nil {
			return nil, fmt.Errorf("create manta buffer parser: %w", err)
		}
	} else {
		mp, err = manta.NewStreamParser(decompressed)
		if err != nil {
			return nil, fmt.Errorf("create manta stream parser: %w", err)
		}
	}

	return runParser(mp, w, opts, start)
}

// ParseBytes parses an uncompressed .dem byte slice using manta.NewParser (fast path).
func ParseBytes(data []byte, w io.Writer, opts Options) (*Stats, error) {
	start := time.Now()
	mp, err := manta.NewParser(data)
	if err != nil {
		return nil, fmt.Errorf("create manta parser: %w", err)
	}
	return runParser(mp, w, opts, start)
}

func runParser(mp *manta.Parser, w io.Writer, opts Options, start time.Time) (*Stats, error) {
	if opts.MaxPings <= 0 {
		opts.MaxPings = defaultMaxPings
	}

	bw := bufio.NewWriterSize(w, 256*1024)
	rp := &ReplayParser{
		mp:                   mp,
		out:                  bw,
		opts:                 opts,
		nameToSlot:           make(map[string]int, 24),
		abilitiesTracking:    make(map[string]map[string]int, 16),
		abilitiesTrackEmpty:  true,
		combatLogNamesByUnit: make(map[string][2]string, 16),
		slotToPlayerSlot:     make(map[int]int, 16),
		steamIDToPlayerSlot:  make(map[uint64]int, 16),
		cosmeticsMap:         make(map[int]int, 128),
		dotaPlusXPMap:        make(map[int]int, 16),
		logBuffer:            make([]Entry, 0, 2048),
		jsonBuf:              make([]byte, 0, 1024),
		draftOrder:           1,
	}
	if opts.CollectStats {
		rp.stats.TypeCounts = make(map[string]int, 48)
	}
	if opts.Blob {
		rp.finalEntries = make([]Entry, 0, 131072)
	}

	rp.greevilsVisitor = NewGreevilsGreedVisitor(rp.nameToSlot)
	rp.trackVisitor = NewTrackVisitor()
	rp.wardTracker = NewWardTracker(WardCallbacks{
		OnPlaced: func(e *manta.Entity) {
			rp.emit(rp.buildWardEntry(e))
		},
		OnKilled: func(e *manta.Entity, killer string) {
			entry := rp.buildWardEntry(e)
			entry.AttackerName = killer
			rp.emit(entry)
		},
		OnExpired: func(e *manta.Entity) {
			rp.emit(rp.buildWardEntry(e))
		},
	})

	rp.registerCallbacks()

	if err := mp.Start(); err != nil {
		return nil, err
	}
	rp.wardTracker.FlushTick()
	rp.flushLogBuffer()

	if rp.writeErr != nil {
		return nil, rp.writeErr
	}
	if opts.Blob {
		if !rp.epilogue {
			return nil, fmt.Errorf("no epilogue found in replay")
		}
		blob := CreateParsedDataBlob(rp.finalEntries)
		raw, err := json.Marshal(blob)
		if err != nil {
			return nil, fmt.Errorf("marshal parsed blob: %w", err)
		}
		if _, err := bw.Write(raw); err != nil {
			return nil, err
		}
	}
	if err := bw.Flush(); err != nil {
		return nil, err
	}

	rp.stats.Entries = rp.entryCount
	rp.stats.GameBuild = mp.GameBuild
	rp.stats.FinalTick = mp.Tick
	rp.stats.GameStartTime = rp.gameStartTime
	rp.stats.EpilogueSeen = rp.epilogue
	rp.stats.DurationMs = float64(time.Since(start).Microseconds()) / 1000.0
	return &rp.stats, nil
}

func (rp *ReplayParser) registerCallbacks() {
	cb := rp.mp.Callbacks

	// Note: we deliberately avoid registering OnCNETMsg_Tick or OnCDemoPacket
	// so manta stays on its zero-allocation envelope_fast.go fast path.
	// manta updates rp.mp.NetTick inside fastNetTick (priority -10) before
	// PacketEntities (priority 5) triggers OnEntity.

	cb.OnCDOTAUserMsg_SpectatorPlayerUnitOrders(rp.onUnitOrders)
	cb.OnCDOTAUserMsg_LocationPing(rp.onLocationPing)
	cb.OnCDOTAUserMsg_ChatEvent(rp.onChatEvent)
	cb.OnCDOTAUserMsg_ChatMessage(rp.onChatMessage)
	cb.OnCDOTAUserMsg_ChatWheel(rp.onChatWheel)
	cb.OnCUserMessageSayText2(rp.onSayText2)
	cb.OnCMsgDOTACombatLogEntry(rp.onCombatLogEntry)
	cb.OnCDemoFileInfo(rp.onFileInfo)

	rp.mp.OnEntity(rp.onEntity)
}

func (rp *ReplayParser) emit(e Entry) {
	if rp.writeErr != nil {
		return
	}
	if !rp.epilogue && rp.gameStartTime == 0 && rp.logBuffer != nil {
		rp.logBuffer = append(rp.logBuffer, e)
		return
	}
	e.Time -= rp.gameStartTime
	rp.entryCount++
	if rp.opts.CollectStats {
		rp.stats.TypeCounts[e.Type]++
	}
	if rp.opts.Blob {
		rp.finalEntries = append(rp.finalEntries, e)
		return
	}
	rp.jsonBuf = appendEntryJSON(rp.jsonBuf[:0], &e)
	if _, err := rp.out.Write(rp.jsonBuf); err != nil {
		rp.writeErr = err
		return
	}
}

func (rp *ReplayParser) flushLogBuffer() {
	if rp.logBuffer == nil {
		return
	}
	buf := rp.logBuffer
	rp.logBuffer = nil
	for i := range buf {
		rp.emit(buf[i])
	}
}

func (rp *ReplayParser) lookupCombatLogName(idx uint32) string {
	s, ok := rp.mp.LookupStringByIndex("CombatLogNames", int32(idx))
	if !ok {
		return ""
	}
	return s
}

func (rp *ReplayParser) getPlayerSlotFromEntity(e *manta.Entity) *int {
	if e == nil {
		return nil
	}
	slot, ok := getEntityInt32(e, "m_nPlayerID")
	if !ok {
		slot, ok = getEntityInt32(e, "m_iPlayerID")
	}
	if !ok {
		slot, ok = getEntityInt32(e, "m_iPlayerOwnerID")
	}
	if !ok {
		return nil
	}
	return intPtr(int(slot / 2))
}

func (rp *ReplayParser) onUnitOrders(m *dota.CDOTAUserMsg_SpectatorPlayerUnitOrders) error {
	e := rp.mp.FindEntity(m.GetEntindex())
	entry := Entry{
		Time: rp.gameTime,
		Type: "actions",
		Slot: rp.getPlayerSlotFromEntity(e),
		Key:  strconv.Itoa(int(m.GetOrderType())),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) onLocationPing(m *dota.CDOTAUserMsg_LocationPing) error {
	rp.pingCount++
	if rp.pingCount > rp.opts.MaxPings {
		return nil
	}
	entry := Entry{
		Time: rp.gameTime,
		Type: "pings",
		Slot: intPtr(int(m.GetPlayerId())),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) onChatEvent(m *dota.CDOTAUserMsg_ChatEvent) error {
	entry := Entry{
		Time:    rp.gameTime,
		Type:    m.GetType().String(),
		Player1: intPtr(int(m.GetPlayerid_1())),
		Player2: intPtr(int(m.GetPlayerid_2())),
		Value:   intPtr(int(m.GetValue())),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) onChatMessage(m *dota.CDOTAUserMsg_ChatMessage) error {
	ch := m.GetChannelType()
	typ := strconv.FormatUint(uint64(ch), 10)
	if ch == 11 {
		typ = "chat"
	}
	entry := Entry{
		Time: rp.gameTime,
		Type: typ,
		Slot: intPtr(int(m.GetSourcePlayerId())),
		Key:  m.GetMessageText(),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) onChatWheel(m *dota.CDOTAUserMsg_ChatWheel) error {
	entry := Entry{
		Time: rp.gameTime,
		Type: "chatwheel",
		Slot: intPtr(int(m.GetPlayerId())),
		Key:  strconv.FormatUint(uint64(m.GetChatMessageId()), 10),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) onSayText2(m *dota.CUserMessageSayText2) error {
	e := rp.mp.FindEntity(m.GetEntityindex())
	entry := Entry{
		Time: rp.gameTime,
		Type: "chat",
		Unit: m.GetParam1(),
		Key:  m.GetParam2(),
		Slot: rp.getPlayerSlotFromEntity(e),
	}
	rp.emit(entry)
	return nil
}

func (rp *ReplayParser) assistSlots(m *dota.CMsgDOTACombatLogEntry) []int {
	raw := m.GetAssistPlayers()
	if len(raw) == 0 {
		return nil
	}
	slots := make([]int, 0, len(raw))
	for _, pid := range raw {
		for i := 0; i < numPlayers; i++ {
			if rp.validIndices[i] == int(pid) {
				slots = append(slots, i)
			}
		}
	}
	if len(slots) == 0 {
		return nil
	}
	return slots
}

func (rp *ReplayParser) onCombatLogEntry(m *dota.CMsgDOTACombatLogEntry) error {
	rp.gameTime = roundFloat32(m.GetTimestamp())
	clType := m.GetType()

	attackerName := rp.lookupCombatLogName(m.GetAttackerName())
	targetName := rp.lookupCombatLogName(m.GetTargetName())
	sourceName := rp.lookupCombatLogName(m.GetDamageSourceName())
	targetSourceName := rp.lookupCombatLogName(m.GetTargetSourceName())
	inflictorName := rp.lookupCombatLogName(m.GetInflictorName())

	// Feed WardTracker before emitting
	rp.wardTracker.OnCombatLogEntry(clType, targetName, sourceName)

	entry := Entry{
		Time:             rp.gameTime,
		Type:             clType.String(),
		AttackerName:     attackerName,
		TargetName:       targetName,
		SourceName:       sourceName,
		TargetSourceName: targetSourceName,
		Inflictor:        inflictorName,
		AttackerHero:     boolPtr(m.GetIsAttackerHero()),
		TargetHero:       boolPtr(m.GetIsTargetHero()),
		AttackerIllusion: boolPtr(m.GetIsAttackerIllusion()),
		TargetIllusion:   boolPtr(m.GetIsTargetIllusion()),
		Value:            intPtr(int(int32(m.GetValue()))),
	}

	if clType == dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_DEATH && m.GetIsTargetHero() {
		entry.Tick = intPtr(int(rp.mp.Tick))
		entry.AssistSlots = rp.assistSlots(m)
	}

	if stun := m.GetStunDuration(); isFiniteFloat32(stun) && stun > 0 {
		entry.StunDuration = float32Ptr(stun)
	}
	if slow := m.GetSlowDuration(); isFiniteFloat32(slow) && slow > 0 {
		entry.SlowDuration = float32Ptr(slow)
	}

	switch clType {
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_PURCHASE:
		entry.ValueName = rp.lookupCombatLogName(m.GetValue())
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_GOLD:
		entry.GoldReason = intPtr(int(m.GetGoldReason()))
	case dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_XP:
		entry.XPReason = intPtr(int(m.GetXpReason()))
	}

	entry.GreevilsGreedStack = rp.greevilsVisitor.Visit(
		rp.gameTime, clType, attackerName, targetName, inflictorName, m.GetIsAttackerIllusion(),
	)
	if ts := rp.trackVisitor.Visit(clType, attackerName, targetName, inflictorName); ts != nil {
		entry.TrackedDeath = boolPtr(ts.Tracked)
		entry.TrackedSourceName = ts.Inflictor
	}

	if clType == dota.DOTA_COMBATLOG_TYPES_DOTA_COMBATLOG_GAME_STATE {
		val := m.GetValue()
		if val == 6 {
			rp.postGame = true
		}
		if val == 5 && rp.gameStartTime == 0 {
			rp.gameStartTime = entry.Time
			rp.flushLogBuffer()
		}
	}

	// Java Clarity checks cle.getType().ordinal() <= 19; because
	// DOTA_COMBATLOG_INVALID (-1) occupies ordinal 0, ordinal 19 corresponds
	// to protobuf enum value 18 (DOTA_COMBATLOG_PLAYERSTATS).
	if int32(clType) >= 0 && int32(clType) <= 18 {
		rp.emit(entry)
	}
	return nil
}

func (rp *ReplayParser) onFileInfo(m *dota.CDemoFileInfo) error {
	cosmeticsJSON, _ := json.Marshal(rp.cosmeticsMap)
	rp.emit(Entry{
		Time: 0,
		Type: "cosmetics",
		Key:  string(cosmeticsJSON),
	})

	dotaPlusJSON, _ := json.Marshal(rp.dotaPlusXPMap)
	rp.emit(Entry{
		Time: 0,
		Type: "dotaplus",
		Key:  string(dotaPlusJSON),
	})

	epilogueJSON, _ := json.Marshal(m)
	rp.emit(Entry{
		Time: 0,
		Type: "epilogue",
		Key:  string(epilogueJSON),
	})

	rp.epilogue = true
	rp.flushLogBuffer()
	return nil
}

func (rp *ReplayParser) onEntity(e *manta.Entity, op manta.EntityOp) error {
	// Detect tick boundary to run per-tick logic once per game tick while
	// keeping manta on its zero-allocation envelope fast path.
	if !rp.hasLastTick || rp.mp.Tick != rp.lastTick {
		if rp.hasLastTick {
			rp.wardTracker.FlushTick()
		}
		rp.lastTick = rp.mp.Tick
		rp.hasLastTick = true
		rp.onTickStart()
	}

	className := e.GetClassName()

	// Track singleton entities
	if op.Flag(manta.EntityOpCreated) {
		switch className {
		case "CDOTAGamerulesProxy":
			rp.gameRulesProxy = e
		case "CDOTA_PlayerResource":
			rp.playerResource = e
			rp.prDirty = true
		case "CDOTA_DataDire":
			rp.dataDire = e
		case "CDOTA_DataRadiant":
			rp.dataRadiant = e
		}
	} else if op.Flag(manta.EntityOpDeleted) {
		switch e {
		case rp.gameRulesProxy:
			rp.gameRulesProxy = nil
		case rp.playerResource:
			rp.playerResource = nil
			rp.prDirty = false
		case rp.dataDire:
			rp.dataDire = nil
		case rp.dataRadiant:
			rp.dataRadiant = nil
		}
	} else if e == rp.playerResource && op.Flag(manta.EntityOpUpdated) {
		rp.prDirty = true
	}

	// Track ward lifecycle
	if className == wardClassObs || className == wardClassSen {
		rp.wardTracker.OnEntity(e, op)
	}

	// Handle EntityEntered events (cosmetics, neutral tokens, neutral items)
	if op.Flag(manta.EntityOpEntered) {
		rp.onEntityEntered(e, className)
	}

	return nil
}

func (rp *ReplayParser) onEntityEntered(e *manta.Entity, className string) {
	if className == "CDOTAWearableItem" {
		accountID, ok1 := getEntityInt32(e, "m_iAccountID")
		itemDefIdx, ok2 := getEntityInt32(e, "m_iItemDefinitionIndex")
		if ok1 && ok2 && accountID > 0 {
			accountID64 := uint64(76561197960265728) + uint64(accountID)
			if playerSlot, ok := rp.steamIDToPlayerSlot[accountID64]; ok {
				rp.cosmeticsMap[int(itemDefIdx)] = playerSlot
			}
		}
		return
	}

	if strings.HasPrefix(className, "CDOTA_Item_Tier") && strings.HasSuffix(className, "Token") {
		rp.emit(Entry{
			Time: rp.gameTime,
			Type: "neutral_token",
			Slot: rp.getPlayerSlotFromEntity(e),
			Key:  className[len("CDOTA_Item_"):],
		})
		return
	}

	if strings.HasPrefix(className, "CDOTA_Item_") {
		activeDrop, hasActive := e.GetBool("m_bIsNeutralActiveDrop")
		passiveDrop, hasPassive := e.GetBool("m_bIsNeutralPassiveDrop")
		dropTeam, hasTeam := getEntityInt32(e, "m_nNeutralDropTeam")
		if hasTeam && dropTeam != 0 && ((hasActive && activeDrop) || (hasPassive && passiveDrop)) {
			entry := Entry{
				Time: rp.gameTime,
				Type: "neutral_item_history",
				Slot: rp.getPlayerSlotFromEntity(e),
				Key:  className[len("CDOTA_Item_"):],
			}
			if hasActive {
				entry.IsNeutralActiveDrop = boolPtr(activeDrop)
			}
			if hasPassive {
				entry.IsNeutralPassiveDrop = boolPtr(passiveDrop)
			}
			rp.emit(entry)
		}
	}
}

func (rp *ReplayParser) onTickStart() {
	grp := rp.gameRulesProxy
	pr := rp.playerResource
	dData := rp.dataDire
	rData := rp.dataRadiant

	if pr != nil && rp.initDone && rp.prDirty {
		rp.trackAssistCounters(pr)
		rp.prDirty = false
	}

	var draftStage *int
	if grp != nil {
		if ds, ok := getEntityInt32(grp, "m_pGameRules.m_nGameState"); ok {
			draftStage = intPtr(int(ds))
		}

		if oldTime, ok := grp.GetFloat32("m_pGameRules.m_fGameTime"); ok && oldTime != 0 {
			rp.gameTime = roundFloat32(oldTime)
		} else if isPaused, ok := grp.GetBool("m_pGameRules.m_bGamePaused"); ok {
			// 7.32e+: compute game time from server tick minus paused ticks
			timeTick := int(rp.mp.NetTick)
			if isPaused {
				if pst, ok := getEntityInt32(grp, "m_pGameRules.m_nPauseStartTick"); ok {
					timeTick = int(pst)
				}
			}
			pausedTicks, _ := getEntityInt32(grp, "m_pGameRules.m_nTotalPausedTicks")
			rp.gameTime = roundFloat32(float32(timeTick-int(pausedTicks)) / 30.0)

			if isPaused && !rp.wasPaused {
				rp.pauseStartTick = timeTick
				rp.pauseStartGameTime = rp.gameTime
				rp.wasPaused = true
			} else if !isPaused && rp.wasPaused {
				pauseDuration := roundFloat32(float32(timeTick-rp.pauseStartTick) / 30.0)
				if pauseDuration > 0 {
					rp.emit(Entry{
						Time:  rp.pauseStartGameTime,
						Type:  "game_paused",
						Key:   "pause_duration",
						Value: intPtr(pauseDuration),
					})
				}
				rp.wasPaused = false
			}
		}

		if gs, ok := grp.GetFloat32("m_pGameRules.m_flGameStartTime"); ok {
			currGameStartTime := roundFloat32(gs)
			if rp.gameStartTime == 0 && currGameStartTime != 0 {
				rp.gameStartTime = currGameStartTime
				rp.flushLogBuffer()
			}
		}

		if draftStage != nil && *draftStage == 2 {
			if !rp.draftStartTimeProcessed {
				if inControl, ok := getEntityUint64(grp, "m_pGameRules.m_iPlayerIDsInControl"); ok && inControl != 0 {
					rp.emit(Entry{
						Time: rp.gameTime,
						Type: "draft_start",
					})
					rp.draftStartTimeProcessed = true
				}
			}

			var draftHeroes [24]int32
			for i := 0; i < 14; i++ {
				if v, ok := getEntityInt32(grp, propBannedHeroes[i]); ok {
					draftHeroes[i] = v
				}
			}
			for i := 0; i < 10; i++ {
				if v, ok := getEntityInt32(grp, propSelectedDraftHeroes[i]); ok {
					draftHeroes[14+i] = v
				}
			}

			for i := 0; i < 24; i++ {
				if draftHeroes[i] > 0 && !rp.draftOrderProcessed[i] {
					rp.draftOrderProcessed[i] = true
					entry := Entry{
						Time:       rp.gameTime,
						Type:       "draft_timings",
						DraftOrder: intPtr(rp.draftOrder),
						Pick:       boolPtr(i >= 14),
						HeroID:     intPtr(int(draftHeroes[i])),
					}
					rp.draftOrder++
					if activeTeam, ok := getEntityInt32(grp, "m_pGameRules.m_iActiveTeam"); ok {
						entry.DraftActiveTeam = intPtr(int(activeTeam))
					}
					if ex0, ok := grp.GetFloat32("m_pGameRules.m_fExtraTimeRemaining.0000"); ok {
						entry.DraftExtime0 = intPtr(roundFloat32(ex0))
					}
					if ex1, ok := grp.GetFloat32("m_pGameRules.m_fExtraTimeRemaining.0001"); ok {
						entry.DraftExtime1 = intPtr(roundFloat32(ex1))
					}
					rp.emit(entry)
				}
			}
		}

		if !rp.hasInterval && rp.gameTime != 0 {
			rp.nextInterval = rp.gameTime
			rp.hasInterval = true
		}
	}

	if pr == nil {
		return
	}

	// Initialize player slot mapping once all 10 players are assigned teams.
	if !rp.initDone {
		added := 0
		hasWaitingForDraft := false
		playerEntries := make([]Entry, 0, numPlayers)

		for i := 0; added < numPlayers && i < 30; i++ {
			playerTeam, ok1 := getEntityInt32(pr, propPlayerTeam[i])
			teamSlot, ok2 := getEntityInt32(pr, propTeamSlot[i])
			steamID, ok3 := getEntityUint64(pr, propPlayerSteamID[i])
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			if playerTeam == 2 || playerTeam == 3 {
				pslot := int(teamSlot)
				if playerTeam == 3 {
					pslot += 128
				}
				playerEntries = append(playerEntries, Entry{
					Time:  rp.gameTime,
					Type:  "player_slot",
					Key:   strIndex[added],
					Value: intPtr(pslot),
				})
				rp.validIndices[added] = i
				added++
				rp.slotToPlayerSlot[added] = pslot
				rp.steamIDToPlayerSlot[steamID] = pslot
			} else if playerTeam == 14 {
				hasWaitingForDraft = true
				break
			}
		}

		if !hasWaitingForDraft && added > 0 {
			for _, pe := range playerEntries {
				rp.emit(pe)
			}
			rp.initDone = true
		}
	}

	// Emit 1-second interval player snapshots
	if rp.initDone && !rp.postGame && rp.gameTime >= rp.nextInterval {
		for i := 0; i < numPlayers; i++ {
			vi := rp.validIndices[i]
			hero, _ := getEntityInt32(pr, propSelectedHeroID[vi])
			handle, _ := getEntityUint64(pr, propSelectedHeroHandle[vi])
			playerTeam, _ := getEntityInt32(pr, propPlayerTeam[vi])
			teamSlot32, _ := getEntityInt32(pr, propTeamSlot[vi])
			teamSlot := int(teamSlot32)

			var variant *int
			if v, ok := getEntityInt32(pr, propSelectedHeroVariant[vi]); ok {
				variant = intPtr(int(v))
			}
			var facetHeroID *int

			dataTeam := dData
			if playerTeam == 2 {
				dataTeam = rData
			}

			entry := Entry{
				Time:  rp.gameTime,
				Type:  "interval",
				Slot:  intPtr(i),
				Stage: draftStage,
			}

			if v, ok := pr.GetBool(propHasRepicked[vi]); ok {
				entry.Repicked = boolPtr(v)
			}
			if v, ok := pr.GetBool(propHasRandomed[vi]); ok {
				entry.Randomed = boolPtr(v)
			}
			if v, ok := pr.GetBool(propHasPredictedVictory[vi]); ok {
				entry.PredVict = boolPtr(v)
			}
			if v, ok := getEntityInt32(pr, propFirstBloodClaimed[vi]); ok {
				entry.FirstbloodClaimed = intPtr(int(v))
			}
			if v, ok := pr.GetFloat32(propTeamFightPartic[vi]); ok && isFiniteFloat32(v) {
				entry.TeamfightPartic = float32Ptr(v)
			}
			if v, ok := getEntityInt32(pr, propLevel[vi]); ok {
				entry.Level = intPtr(int(v))
			}
			if v, ok := getEntityInt32(pr, propKills[vi]); ok {
				entry.Kills = intPtr(int(v))
			}
			if v, ok := getEntityInt32(pr, propDeaths[vi]); ok {
				entry.Deaths = intPtr(int(v))
			}
			if v, ok := getEntityInt32(pr, propAssists[vi]); ok {
				entry.Assists = intPtr(int(v))
			}

			if dataTeam != nil && teamSlot >= 0 && teamSlot < 16 {
				if v, ok := getEntityInt32(dataTeam, propDenyCount[teamSlot]); ok {
					entry.Denies = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propObsPlaced[teamSlot]); ok {
					entry.ObsPlaced = intPtr(int(v))
					entry.ObserversPlaced = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propSenPlaced[teamSlot]); ok {
					entry.SenPlaced = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propCreepsStacked[teamSlot]); ok {
					entry.CreepsStacked = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propCampsStacked[teamSlot]); ok {
					entry.CampsStacked = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propRunePickups[teamSlot]); ok {
					entry.RunePickups = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propTowerKills[teamSlot]); ok {
					entry.TowersKilled = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propRoshanKills[teamSlot]); ok {
					entry.RoshansKilled = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propNetWorth[teamSlot]); ok {
					entry.Networth = intPtr(int(v))
				}
				if v, ok := dataTeam.GetFloat32(propHeroDamage[teamSlot]); ok {
					entry.HeroDamage = intPtr(roundFloat32(v))
				}
				if v, ok := getEntityInt32(dataTeam, propTotalEarnedGold[teamSlot]); ok {
					entry.Gold = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propLastHitCount[teamSlot]); ok {
					entry.LH = intPtr(int(v))
				}
				if v, ok := getEntityInt32(dataTeam, propTotalEarnedXP[teamSlot]); ok {
					entry.XP = intPtr(int(v))
				}
				if v, ok := dataTeam.GetFloat32(propStuns[teamSlot]); ok && isFiniteFloat32(v) {
					entry.Stuns = float32Ptr(v)
				}
				if v, ok := dataTeam.GetFloat32(propTowerDamage[teamSlot]); ok {
					entry.TowerDamage = intPtr(roundFloat32(v))
				}
			}

			heroEnt := rp.mp.FindEntityByHandle(handle)
			if heroEnt != nil {
				cx, okCX := getEntityInt32(heroEnt, "CBodyComponent.m_cellX")
				cy, okCY := getEntityInt32(heroEnt, "CBodyComponent.m_cellY")
				vx, okVX := heroEnt.GetFloat32("CBodyComponent.m_vecX")
				vy, okVY := heroEnt.GetFloat32("CBodyComponent.m_vecY")
				if okCX && okCY && okVX && okVY {
					if px, ok := preciseLocation(cx, vx); ok {
						entry.X = float32Ptr(px)
					}
					if py, ok := preciseLocation(cy, vy); ok {
						entry.Y = float32Ptr(py)
					}
				}

				if fk, ok := getEntityUint64(heroEnt, "m_iHeroFacetKey"); ok {
					facetHeroID = intPtr(int(fk >> 32))
					variant = intPtr(int(fk & 0xFF))
				}

				unitName := heroEnt.GetClassName()
				entry.Unit = unitName
				entry.HeroID = intPtr(int(hero))
				entry.Variant = variant
				entry.FacetHeroID = facetHeroID
				if ls, ok := getEntityInt32(heroEnt, "m_lifeState"); ok {
					entry.LifeState = intPtr(int(ls))
				}

				if hero > 0 && strings.HasPrefix(unitName, "CDOTA_Unit_Hero_") {
					clNames := rp.combatLogNamesForUnit(unitName)
					clName := clNames[0]
					rp.nameToSlot[clNames[0]] = i
					rp.nameToSlot[clNames[1]] = i

					abilities := rp.getHeroAbilities(heroEnt)
					heroLevels := rp.abilitiesTracking[clName]
					if heroLevels == nil {
						heroLevels = make(map[string]int, 16)
						rp.abilitiesTracking[clName] = heroLevels
					}
					for _, ab := range abilities {
						prevLvl, exists := heroLevels[ab.ID]
						if !exists || prevLvl != ab.AbilityLevel || rp.abilitiesTrackEmpty {
							rp.emit(Entry{
								Time:         rp.gameTime,
								Type:         "DOTA_ABILITY_LEVEL",
								TargetName:   clName,
								ValueName:    ab.ID,
								AbilityLevel: intPtr(ab.AbilityLevel),
							})
							heroLevels[ab.ID] = ab.AbilityLevel
							rp.abilitiesTrackEmpty = false
						}
					}

					inv := rp.getHeroInventory(heroEnt)
					entry.HeroInventory = inv
					playerVal := i
					if i >= 5 {
						playerVal = 123 + i
					}

					if rp.gameTime-rp.gameStartTime-1 == 0 {
						for _, item := range inv {
							rp.emit(Entry{
								Time:             rp.gameTime,
								Type:             "STARTING_ITEM",
								TargetName:       clName,
								ValueName:        item.ID,
								Slot:             intPtr(i),
								Value:            intPtr(playerVal),
								ItemSlot:         intPtr(item.Slot),
								Charges:          item.NumCharges,
								SecondaryCharges: item.NumSecondaryCharges,
							})
						}
					}

					if !rp.startingItemsWritten[i] && inv != nil {
						rp.startingItemsWritten[i] = true
						for _, item := range inv {
							rp.emit(Entry{
								Time:       rp.gameTime,
								Type:       "DOTA_COMBATLOG_PURCHASE",
								Slot:       intPtr(i),
								Value:      intPtr(playerVal),
								ValueName:  item.ID,
								TargetName: clName,
								Charges:    item.NumCharges,
							})
						}
					}
				}
			}

			rp.emit(entry)
		}
		rp.nextInterval += intervalSeconds
	}

	// Extract Dota Plus hero badge XP once the game enters post-game
	if rp.postGame && !rp.dotaPlusProcessed {
		for i := 0; i < numPlayers; i++ {
			xp, _ := getEntityInt32(pr, propBadgeXP[i])
			if steamID, ok := getEntityUint64(pr, propPlayerSteamID[i]); ok {
				if pslot, exists := rp.steamIDToPlayerSlot[steamID]; exists {
					rp.dotaPlusXPMap[pslot] = int(xp)
				}
			}
		}
		rp.dotaPlusProcessed = true
	}
}

func (rp *ReplayParser) trackAssistCounters(pr *manta.Entity) {
	tick := int(rp.mp.Tick)
	for i := 0; i < numPlayers; i++ {
		vi := rp.validIndices[i]
		if v, ok := getEntityInt32(pr, propAssists[vi]); ok {
			rp.emitCounterIncrease("assist_tick", i, int(v), &rp.lastAssists[i], tick)
		}
		if v, ok := getEntityInt32(pr, propDeaths[vi]); ok {
			rp.emitCounterIncrease("death_tick", i, int(v), &rp.lastDeaths[i], tick)
		}
		if v, ok := getEntityInt32(pr, propKills[vi]); ok {
			rp.emitCounterIncrease("kill_tick", i, int(v), &rp.lastKills[i], tick)
		}
	}
}

func (rp *ReplayParser) emitCounterIncrease(typ string, slot int, value int, last **int, tick int) {
	prev := *last
	vCopy := value
	*last = &vCopy
	if prev != nil && value > *prev {
		rp.emit(Entry{
			Time:  rp.gameTime,
			Type:  typ,
			Slot:  intPtr(slot),
			Value: intPtr(value - *prev),
			Tick:  intPtr(tick),
		})
	}
}

func (rp *ReplayParser) getHeroInventory(eHero *manta.Entity) []Item {
	inv := make([]Item, 0, 8)
	for i := 0; i < 8; i++ {
		hItem, ok := getEntityUint64(eHero, propHeroItems[i])
		if !ok || hItem == invalidHandle {
			continue
		}
		eItem := rp.mp.FindEntityByHandle(hItem)
		if eItem == nil {
			continue
		}
		nameIdx, ok := getAbilityStringTableIndex(eItem)
		if !ok {
			continue
		}
		itemName, ok := rp.mp.LookupStringByIndex("EntityNames", nameIdx)
		if !ok || itemName == "" {
			continue
		}
		item := Item{
			ID:   itemName,
			Slot: i,
		}
		if charges, ok := getEntityInt32(eItem, "m_iCurrentCharges"); ok && charges != 0 {
			item.NumCharges = intPtr(int(charges))
		}
		if secCharges, ok := getEntityInt32(eItem, "m_iSecondaryCharges"); ok && secCharges != 0 {
			item.NumSecondaryCharges = intPtr(int(secCharges))
		}
		inv = append(inv, item)
	}
	return inv
}

func (rp *ReplayParser) getHeroAbilities(eHero *manta.Entity) []Ability {
	list := make([]Ability, 0, 16)
	for i := 0; i < 32; i++ {
		hAbility, ok := getEntityUint64(eHero, propHeroAbilities[i])
		if !ok {
			hAbility, ok = getEntityUint64(eHero, propHeroVecAbilities[i])
		}
		if !ok || hAbility == invalidHandle {
			continue
		}
		eAbility := rp.mp.FindEntityByHandle(hAbility)
		if eAbility == nil {
			continue
		}
		nameIdx, ok := getAbilityStringTableIndex(eAbility)
		if !ok {
			continue
		}
		abName, ok := rp.mp.LookupStringByIndex("EntityNames", nameIdx)
		if !ok || abName == "" {
			continue
		}
		lvl, ok := getEntityInt32(eAbility, "m_iLevel")
		if !ok {
			continue
		}
		list = append(list, Ability{
			ID:           abName,
			AbilityLevel: int(lvl),
		})
	}
	return list
}

func (rp *ReplayParser) buildWardEntry(e *manta.Entity) Entry {
	isObserver := !strings.Contains(e.GetClassName(), "TrueSight")
	entry := Entry{
		Time:    rp.gameTime,
		EHandle: intPtr(int((uint32(e.GetSerial()) << 14) | uint32(e.GetIndex()))),
	}

	cx, okCX := getEntityInt32(e, "CBodyComponent.m_cellX")
	cy, okCY := getEntityInt32(e, "CBodyComponent.m_cellY")
	cz, okCZ := getEntityInt32(e, "CBodyComponent.m_cellZ")
	vx, okVX := e.GetFloat32("CBodyComponent.m_vecX")
	vy, okVY := e.GetFloat32("CBodyComponent.m_vecY")
	vz, okVZ := e.GetFloat32("CBodyComponent.m_vecZ")
	if okCX && okCY && okCZ && okVX && okVY && okVZ {
		if px, ok := preciseLocation(cx, vx); ok {
			entry.X = float32Ptr(px)
		}
		if py, ok := preciseLocation(cy, vy); ok {
			entry.Y = float32Ptr(py)
		}
		if pz, ok := preciseLocation(cz, vz); ok {
			entry.Z = float32Ptr(pz)
		}
	}

	lifeState, _ := getEntityInt32(e, "m_lifeState")
	entityLeft := lifeState == 1
	entry.EntityLeft = boolPtr(entityLeft)
	if isObserver {
		entry.Type = "obs"
	} else {
		entry.Type = "sen"
	}
	if entityLeft {
		entry.Type += "_left"
	}

	if ownerHandle, ok := getEntityUint64(e, "m_hOwnerEntity"); ok {
		ownerEnt := rp.mp.FindEntityByHandle(ownerHandle)
		entry.Slot = rp.getPlayerSlotFromEntity(ownerEnt)
	}
	return entry
}

func (rp *ReplayParser) combatLogNamesForUnit(unit string) [2]string {
	if cached, ok := rp.combatLogNamesByUnit[unit]; ok {
		return cached
	}
	ending := unit[len("CDOTA_Unit_Hero_"):]
	var sb strings.Builder
	sb.WriteString("npc_dota_hero")
	for _, r := range ending {
		if unicode.IsUpper(r) {
			sb.WriteByte('_')
			sb.WriteRune(unicode.ToLower(r))
		} else {
			sb.WriteRune(r)
		}
	}
	names := [2]string{
		"npc_dota_hero_" + strings.ToLower(ending),
		sb.String(),
	}
	rp.combatLogNamesByUnit[unit] = names
	return names
}

func getAbilityStringTableIndex(e *manta.Entity) (int32, bool) {
	if idx, ok := getEntityInt32(e, "m_pEntity.m_nameStringTableIndex"); ok {
		return idx, true
	}
	return getEntityInt32(e, "m_pEntity.m_nameStringableIndex")
}

func getEntityInt32(e *manta.Entity, name string) (int32, bool) {
	if v, ok := e.GetInt32(name); ok {
		return v, true
	}
	if v, ok := e.GetUint32(name); ok {
		return int32(v), true
	}
	return 0, false
}

func getEntityUint64(e *manta.Entity, name string) (uint64, bool) {
	if v, ok := e.GetUint64(name); ok {
		return v, true
	}
	if v, ok := e.GetUint32(name); ok {
		return uint64(v), true
	}
	if v, ok := e.GetInt32(name); ok {
		return uint64(uint32(v)), true
	}
	return 0, false
}

func preciseLocation(cell int32, vec float32) (float32, bool) {
	if !isFiniteFloat32(vec) {
		return 0, false
	}
	return (float32(cell)*128.0 + vec) / 128.0, true
}

func isFiniteFloat32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func roundFloat32(v float32) int {
	return int(math.Floor(float64(v) + 0.5))
}
