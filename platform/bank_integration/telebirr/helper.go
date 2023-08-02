package telebirr

type TelebirrConfig struct {
	Caller      Caller      `json:"caller"`
	SPInitiator SPInitiator `json:"spinitiator"`
	OpInitiator OpInitiator `json:"opinitiator"`
	Payee       Payee       `json:"payee"`
	DDMUrl      DDMUrl      `json:"ddmUrl"`
}

type Caller struct {
	CallerType   int    `mapstructure:"caller_type"`
	ThirdPartyID string `mapstructure:"third_party_id"`
	Password     string `mapstructure:"password"`
}

type SPInitiator struct {
	IdentifierType    int    `mapstructure:"identifier_type"`
	Identifier        string `mapstructure:"identifier"`
	SecurityCredentia string `mapstructure:"security_credential"`
}
type OpInitiator struct {
	IdentifierType    int    `mapstructure:"identifier_type"`
	Identifier        string `mapstructure:"identifier"`
	SecurityCredentia string `mapstructure:"security_credential"`
	ShortCode         string `mapstructure:"short_code"`
}
type Payee struct {
	IdentifierType  int    `mapstructure:"identifier_type"`
	IdentifierValue string `mapstructure:"identifier_value"`
}
type DDMUrl struct {
	InitTransResultURL string `mapstructure:"result_url"`
	QueryResultURL     string `mapstructure:"result_url"`
	CancelResultURL    string `mapstructure:"result_url"`
	CreateResultURL    string `mapstructure:"result_url"`
	DDMURL             string `mapstructure:"url"`
	DDMHost            string `mapstructure:"host"`
}
