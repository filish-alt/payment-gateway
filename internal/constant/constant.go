package constant

type Domain string

var (
	Client Domain = "client"
	ACTIVE        = "ACTIVE"
)

type ContextKey any

const (
	Merchant Domain = "merchant"
	User     Domain = "user"
	System   Domain = "system"
)
