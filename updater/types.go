package main

type info struct {
	Name       string `yaml:"name"`
	HugoModule struct {
		FontURL string `yaml:"fontURL"`
	} `yaml:"hugoModule"`
}

type GoogleWebfont struct {
	ID           string     `json:"id,omitempty"`
	Family       string     `json:"family,omitempty"`
	Variants     []*Variant `json:"variants,omitempty"`
	Subsets      []string   `json:"subsets,omitempty"`
	Category     string     `json:"category,omitempty"`
	Version      string     `json:"version,omitempty"`
	LastModified string     `json:"lastModified,omitempty"`
	Popularity   int        `json:"popularity,omitempty"`
	DefSubset    string     `json:"defSubset,omitempty"`
	DefVariant   string     `json:"defVariant,omitempty"`
	SubsetMap    SubsetMap  `json:"subsetMap,omitempty"`
	StoreID      string     `json:"storeID,omitempty"`
}

type Variant struct {
	ID         string `json:"id,omitempty"`
	TTF        string `json:"ttf,omitempty"`
	FontFamily string `json:"fontFamily,omitempty"`
	FontStyle  string `json:"fontStyle,omitempty"`
	FontWeight string `json:"fontWeight,omitempty"`
	Woff2      string `json:"woff2,omitempty"`
	Eot        string `json:"eot,omitempty"`
	Woff       string `json:"woff,omitempty"`
	SVG        string `json:"svg,omitempty"`
}

type SubsetMap struct {
	Cyrillic    bool `json:"cyrillic,omitempty"`
	CyrillicExt bool `json:"cyrillic-ext,omitempty"`
	Greek       bool `json:"greek,omitempty"`
	GreekExt    bool `json:"greek-ext,omitempty"`
	Latin       bool `json:"latin,omitempty"`
	LatinExt    bool `json:"latin-ext,omitempty"`
	Vietnamese  bool `json:"vietnamese,omitempty"`
}
