package parser

// Entry mirrors opendota.Entry from odota/parser so that NDJSON output matches
// the original Clarity-based parser schema field-for-field.
// Pointer fields preserve Gson's null-omission semantics while retaining
// explicit zero/false values whenever a field is populated.
type Entry struct {
	Time         int      `json:"time"`
	Type         string   `json:"type,omitempty"`
	Team         *int     `json:"team,omitempty"`
	Unit         string   `json:"unit,omitempty"`
	Key          string   `json:"key,omitempty"`
	Value        *int     `json:"value,omitempty"`
	FloatValue   *float32 `json:"floatValue,omitempty"`
	BooleanValue *bool    `json:"booleanValue,omitempty"`
	Slot         *int     `json:"slot,omitempty"`
	PlayerSlot   *int     `json:"player_slot,omitempty"`

	// Chat event fields
	Player1 *int `json:"player1,omitempty"`
	Player2 *int `json:"player2,omitempty"`

	// Combat log fields
	AttackerName     string   `json:"attackername,omitempty"`
	TargetName       string   `json:"targetname,omitempty"`
	SourceName       string   `json:"sourcename,omitempty"`
	TargetSourceName string   `json:"targetsourcename,omitempty"`
	AttackerHero     *bool    `json:"attackerhero,omitempty"`
	TargetHero       *bool    `json:"targethero,omitempty"`
	AttackerIllusion *bool    `json:"attackerillusion,omitempty"`
	TargetIllusion   *bool    `json:"targetillusion,omitempty"`
	AbilityLevel     *int     `json:"abilitylevel,omitempty"`
	Inflictor        string   `json:"inflictor,omitempty"`
	GoldReason       *int     `json:"gold_reason,omitempty"`
	XPReason         *int     `json:"xp_reason,omitempty"`
	ValueName        string   `json:"valuename,omitempty"`

	// Entity / interval fields
	Gold          *int     `json:"gold,omitempty"`
	TowerDamage   *int     `json:"tower_damage,omitempty"`
	LH            *int     `json:"lh,omitempty"`
	XP            *int     `json:"xp,omitempty"`
	X             *float32 `json:"x,omitempty"`
	Y             *float32 `json:"y,omitempty"`
	Z             *float32 `json:"z,omitempty"`
	Stuns         *float32 `json:"stuns,omitempty"`
	HeroID        *int     `json:"hero_id,omitempty"`
	Variant       *int     `json:"variant,omitempty"`
	FacetHeroID   *int     `json:"facet_hero_id,omitempty"`
	HeroInventory []Item   `json:"-"` // transient in Java Entry.java

	ItemSlot             *int     `json:"itemslot,omitempty"`
	Charges              *int     `json:"charges,omitempty"`
	SecondaryCharges     *int     `json:"secondary_charges,omitempty"`
	LifeState            *int     `json:"life_state,omitempty"`
	Level                *int     `json:"level,omitempty"`
	Kills                *int     `json:"kills,omitempty"`
	Deaths               *int     `json:"deaths,omitempty"`
	Assists              *int     `json:"assists,omitempty"`
	Denies               *int     `json:"denies,omitempty"`
	EntityLeft           *bool    `json:"entityleft,omitempty"`
	EHandle              *int     `json:"ehandle,omitempty"`
	IsNeutralActiveDrop  *bool    `json:"isNeutralActiveDrop,omitempty"`
	IsNeutralPassiveDrop *bool    `json:"isNeutralPassiveDrop,omitempty"`
	ObsPlaced            *int     `json:"obs_placed,omitempty"`
	SenPlaced            *int     `json:"sen_placed,omitempty"`
	CreepsStacked        *int     `json:"creeps_stacked,omitempty"`
	CampsStacked         *int     `json:"camps_stacked,omitempty"`
	RunePickups          *int     `json:"rune_pickups,omitempty"`
	Repicked             *bool    `json:"repicked,omitempty"`
	Randomed             *bool    `json:"randomed,omitempty"`
	PredVict             *bool    `json:"pred_vict,omitempty"`
	StunDuration         *float32 `json:"stun_duration,omitempty"`
	SlowDuration         *float32 `json:"slow_duration,omitempty"`
	TrackedDeath         *bool    `json:"tracked_death,omitempty"`
	GreevilsGreedStack   *int     `json:"greevils_greed_stack,omitempty"`
	TrackedSourceName    string   `json:"tracked_sourcename,omitempty"`
	FirstbloodClaimed    *int     `json:"firstblood_claimed,omitempty"`
	TeamfightPartic      *float32 `json:"teamfight_participation,omitempty"`
	TowersKilled         *int     `json:"towers_killed,omitempty"`
	RoshansKilled        *int     `json:"roshans_killed,omitempty"`
	ObserversPlaced      *int     `json:"observers_placed,omitempty"`
	DraftOrder           *int     `json:"draft_order,omitempty"`
	Pick                 *bool    `json:"pick,omitempty"`
	DraftActiveTeam      *int     `json:"draft_active_team,omitempty"`
	DraftExtime0         *int     `json:"draft_extime0,omitempty"`
	DraftExtime1         *int     `json:"draft_extime1,omitempty"`
	Networth             *int     `json:"networth,omitempty"`
	HeroDamage           *int     `json:"hero_damage,omitempty"`
	Stage                *int     `json:"stage,omitempty"`
	PosData              *bool    `json:"posData,omitempty"`
	Max                  *bool    `json:"max,omitempty"`
	Interval             *bool    `json:"interval,omitempty"`
	Event                string   `json:"event,omitempty"`
	Killer               *int     `json:"killer,omitempty"`
	Smoke                *bool    `json:"smoke,omitempty"`

	// Assists log fields
	Ambiguous   *bool `json:"ambiguous,omitempty"`
	Tick        *int  `json:"tick,omitempty"`
	AssistSlots []int `json:"assist_slots,omitempty"`

	// Deaths log fields
	GoldLost      *int  `json:"gold_lost,omitempty"`
	GoldFed       *int  `json:"gold_fed,omitempty"`
	GoldFedShared *bool `json:"gold_fed_shared,omitempty"`
	TimeDead      *int  `json:"time_dead,omitempty"`
}

// Item mirrors opendota.Item used during hero inventory inspection.
type Item struct {
	ID                  string
	Slot                int
	NumCharges          *int
	NumSecondaryCharges *int
}

// Ability represents an ability entity attached to a hero.
type Ability struct {
	ID           string
	AbilityLevel int
}

func intPtr(v int) *int             { return &v }
func boolPtr(v bool) *bool          { return &v }
func float32Ptr(v float32) *float32 { return &v }
