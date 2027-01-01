package model

// Optional numbers stay nil until positively observed. Zero is a real value.
type Card struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Attack    *int     `json:"attack"`
	Health    *int     `json:"health"`
	Tier      *int     `json:"techLevel"`
	Tribes    []string `json:"races"`
	Mechanics []string `json:"mechanics"`
	Text      string   `json:"text"`
}
type Catalog struct {
	Build     string `json:"build"`
	Synthetic bool   `json:"synthetic"`
	Source    string `json:"source"`
	SHA256    string `json:"sha256"`
	Cards     []Card `json:"cards"`
}
type Unit struct {
	EntityID    int      `json:"entityID"`
	CardID      string   `json:"cardID"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Attack      *int     `json:"attack"`
	Health      *int     `json:"health"`
	Cost        *int     `json:"cost"`
	Tier        *int     `json:"tier"`
	Tribes      []string `json:"tribes"`
	Mechanics   []string `json:"mechanics"`
	Golden      bool     `json:"golden"`
	Unsupported []string `json:"unsupported,omitempty"`
}

// LoggedPurchase is evidence from the client's option rows. It does not establish live legality.
type LoggedPurchase struct {
	EntityID int  `json:"entityID"`
	Cost     *int `json:"cost"`
}

type State struct {
	GameBuild       string           `json:"gameBuild"`
	CardBuild       string           `json:"cardBuild"`
	Phase           string           `json:"phase"`
	Turn            *int             `json:"turn"`
	Gold            *int             `json:"gold"`
	GoldEstimated   bool             `json:"goldEstimated,omitempty"`
	Tier            *int             `json:"tier"`
	Board           []Unit           `json:"board"`
	Hand            []Unit           `json:"hand"`
	Shop            []Unit           `json:"shop"`
	LoggedPurchases []LoggedPurchase `json:"loggedPurchases,omitempty"`
	HandCapacity    *int             `json:"handCapacity"`
	BoardCapacity   *int             `json:"boardCapacity"`
	LevelCost       *int             `json:"levelCost"`
	RollCost        *int             `json:"rollCost"`
	FreezeCost      *int             `json:"freezeCost"`
	Frozen          *bool            `json:"frozen"`
	Complete        bool             `json:"complete"`
	Mode            string           `json:"gameMode"`
	Unsupported     []string         `json:"unsupported"`
}
type Recommendation struct {
	EntityID    int     `json:"entityID"`
	CardID      string  `json:"cardID"`
	Name        string  `json:"name"`
	Cost        int     `json:"cost"`
	Score       float64 `json:"score"`
	Explanation string  `json:"explanation"`
}
type Action struct {
	Kind        string `json:"kind"`
	Explanation string `json:"explanation"`
}
type Frame struct {
	SchemaVersion   int              `json:"schemaVersion"`
	Mode            string           `json:"mode"`
	Synthetic       bool             `json:"synthetic"`
	Status          string           `json:"status"`
	State           State            `json:"state"`
	Recommendations []Recommendation `json:"recommendations"`
	Action          *Action          `json:"action"`
	Missing         []string         `json:"missing"`
	Warnings        []string         `json:"warnings"`
	Sequence        int              `json:"sequence"`
}

func Int(n int) *int { return &n }
