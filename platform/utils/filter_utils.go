package utils //nolint:all

import (
	"context"
	"errors"
	"paymentgateway/internal/constant"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Domain type
type Domain string

// All domain constants
const (
	Client   Domain = "client"
	Merchant Domain = "merchant"
	User     Domain = "user"
	System   Domain = "system"
	CheckOut Domain = "checkout"
	Internal Domain = "internal"
)

// Flags struct — simple toggle for each domain
type FilterableFlags struct {
	Client   bool
	Merchant bool
	User     bool
	System   bool
	CheckOut bool
	Internal bool
}

// Internal config to hold filterable domains as a map
type FilterConfig struct {
	filterable map[Domain]bool
}

// Constructor — builds the config from flags
func NewFilterConfig(f FilterableFlags) FilterConfig {
	m := make(map[Domain]bool, 6)

	if f.Client {
		m[Client] = true
	}

	if f.Merchant {
		m[Merchant] = true
	}

	if f.User {
		m[User] = true
	}

	if f.System {
		m[System] = true
	}

	if f.CheckOut {
		m[CheckOut] = true
	}

	if f.Internal {
		m[Internal] = true
	}

	return FilterConfig{filterable: m}
}

// Lookup method — check if domain is filterable
func (c FilterConfig) IsFilterable(dom Domain) bool {
	return c.filterable[dom]
}

// Main function — add merchant filter if domain is marked filterable
func AddMerchantFilterToParam(
	param pagewave.PgnFltQueryParams,
	mID string,
	domainStr string,
	flags FilterableFlags,
) (pagewave.PgnFltQueryParams, error) {
	if mID == uuid.Nil.String() {
		return param, errors.New("merchant ID is empty")
	}

	cfg := NewFilterConfig(flags)
	dom := Domain(domainStr)

	if !cfg.IsFilterable(dom) {
		return param, nil
	}

	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+mID+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("merchant_id", "=", mID)
	}

	return param, nil
}
func GetMerchantIDFromContext(c *gin.Context, timeout time.Duration) (merchantID,
	domain string, err error) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()
	// Extract domain from context
	dVal := ctx.Value("x-domain")

	domain, ok := dVal.(string)
	if !ok || domain == "" {
		err = errors.New("missing or invalid 'x-domain' in context")
		return
	}

	switch constant.Domain(domain) {
	case constant.Merchant, constant.Internal:
		tenantVal := ctx.Value("x-tenant")

		merchantID, ok = tenantVal.(string)
		if !ok || merchantID == "" {
			err = errors.New("missing or invalid 'x-tenant' in context for domain: " + domain)
			return
		}
	case constant.CheckOut, constant.System, constant.User:
		merchantID = c.Param("merchant_id")
	default:
		err = errors.New("unsupported domain: " + domain)
		return
	}

	if merchantID == "" {
		merchantID = uuid.Nil.String()
	}

	return
}
