package accounting_client

type BalanceType string

const (
	BalanceTypeCredit BalanceType = "CREDIT"
	BalanceTypeDebit  BalanceType = "DEBIT"
)

type TransactionStatus string

const (
	TransactionStatusPending  TransactionStatus = "PENDING"
	TransactionStatusApproved TransactionStatus = "APPROVED"
	TransactionStatusRejected TransactionStatus = "REJECTED"
)

type AccountType string

const (
	AccountTypeHead AccountType = "HEAD"
	AccountTypeLeaf AccountType = "LEAF"
)

type TransactionType string

const (
	TransactionTypeTransfer TransactionType = "TRANSFER"
	TransactionTypeDeposit  TransactionType = "DEPOSIT"
	TransactionTypeWithdraw TransactionType = "WITHDRAW"
)

type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusPending  AccountStatus = "PENDING"
	AccountStatusInactive AccountStatus = "INACTIVE"
	AccountStatusNoCredit AccountStatus = "NO_CREDIT"
	AccountStatusNoDebit  AccountStatus = "NO_DEBIT"
)

type ChartOfAccount string

const (
	ChartOfAccountAsset    ChartOfAccount = "1000"
	ChartOfAccountLiablity ChartOfAccount = "2000"
	ChartOfAccountEquity   ChartOfAccount = "3000"
	ChartOfAccountRevenue  ChartOfAccount = "4000"
	ChartOfAccountExpense  ChartOfAccount = "5000"
)
