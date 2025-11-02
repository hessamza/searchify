package config

// Config represents the application configuration
type Config struct {
	App          App
	LogLevel     string
	Driver       string
	PgDatabase   PgDatabase
	SearchEngine SearchEngine
	SearchAlias  SearchAlias // Kept for backward compatibility
	ClientRest   RestConfig
}

// App configuration
type App struct {
	RunMigrations bool
}

// PgDatabase configuration
type PgDatabase struct {
	Host        string
	Port        int
	User        string
	Password    string
	Name        string
	SSLMode     string
	SSLRootCert string
	SSLCert     string
	SSLKey      string
}

// SearchEngine configuration (supports both Elasticsearch and OpenSearch)
type SearchEngine struct {
	SearchType string // "elasticsearch" or "opensearch" - defaults to "elasticsearch" if not set
	URL        string // Search engine URL
	User       string // Search engine username
	Password   string // Search engine password
	ReadAlias  string // Read alias for search queries
	WriteAlias string // Write alias for indexing
}

// SearchAlias configuration (deprecated - use SearchEngine.WriteAlias instead)
type SearchAlias struct {
	WriteAlias string
}

// RestConfig configuration
type RestConfig struct {
	IP   string
	Port uint
	CORS string
	URL  string
	Mode string
}
