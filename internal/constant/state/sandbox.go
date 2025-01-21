package state


type OtpBankSampleConfig struct {
	AccountNumber string `json:"account_number"`
	OTP           string `json:"otp"`
}

type PaymentConfig struct {
	BankAccountSample   []string                 `json:"bank_account_sample"`
	PhonenumberSample   []string                 `json:"phone_number_sample"`
	OtpBankSample       []OtpBankSampleConfig    `json:"otp_bank_sample"`
	
}

