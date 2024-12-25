package mock

import (
	"dev.azure.com/2f-capital/go-packages/opa.git"
)

func Init(domains []string, admin string) opa.Client {
	return &opaclient{
		Service: Service{
			Admin:   admin,
			Tenants: make(map[string]*Tenant),
			Status:  "ACTIVE",
			Domain: func() map[string]*Domain {
				m := make(map[string]*Domain)
				for _, v := range domains {
					m[v] = &Domain{
						ID:          v,
						Permissions: make(map[string]*opa.Permission),
					}
				}
				return m
			}(),
		},
	}
}
