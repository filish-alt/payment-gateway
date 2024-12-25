package mock

import (
	"context"
	"strings"

	"dev.azure.com/2f-capital/go-packages/opa.git"
)

func (o *opaclient) Authorize(_ context.Context, request opa.Request) (bool, error) {

	return o.IsAllowed(request), nil
}

func (o *opaclient) IsAllowed(input opa.Request) bool {
	if o.authorize(input) {
		return true
	}
	if o.IsAdmin(input) {
		return true
	}
	return false
}

func (o *opaclient) IsAdmin(input opa.Request) bool {
	service := o.checkService(input.Service)
	if service == nil {
		return false
	}

	return input.Subject == o.Service.Admin
}

func (o *opaclient) authorize(input opa.Request) bool {

	service := o.checkService(input.Service)
	if service == nil {
		return false
	}
	tenant := o.checkTenant(*service, input.Tenant)
	if tenant == nil {
		return false
	}
	user := o.checkUser(*tenant, input.Subject)
	if user == nil {
		return false
	}
	roles := o.checkRoles(*user)

	allowdPerms := []opa.Permission{}
	for _, r := range roles {
		role, err := o.GetRole(context.Background(), input, r.ID)
		if err != nil {
			return false
		}

		allowdPerms = o.eligiblePermssions(role, input.Tenant, func(permission opa.Permission) bool {
			return o.checkPermission(permission) &&
				o.hasResource(input.Resource, permission) &&
				o.hasAction(input.Action, permission) &&
				o.hasFields(input.Fields, permission)
		})
	}

	return len(allowdPerms) > 0
}

func (o *opaclient) checkService(service string) *Service {
	if o.Service.Status == "ACTIVE" {
		return &o.Service
	}
	return nil
}

func (o *opaclient) checkTenant(service Service, tenant string) *Tenant {
	if t, ok := service.Tenants[tenant]; ok && t.Status == "ACTIVE" {
		return t
	}
	return nil
}

func (o *opaclient) checkUser(tenant Tenant, user string) *User {
	if u, ok := tenant.Users[user]; ok && u.Status == "ACTIVE" {
		return u
	}
	return nil
}

func (o *opaclient) checkRoles(user User) []Role {
	roles := []Role{}
	for _, role := range user.Role {

		if role.UserRoleStatus == "ACTIVE" && role.DeletedAt.IsZero() {
			roles = append(roles, *role)
		}
	}
	return roles
}

func (o *opaclient) checkPermission(permission opa.Permission) bool {
	return permission.Status == "ACTIVE" && permission.Statement.Effect == "allow"
}

// Variable expansion helpers
func (o *opaclient) contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func (o *opaclient) noVariables(a string) bool {
	return !o.contains(a, "${")
}

func (o *opaclient) wildcard(a string) bool {
	return strings.HasSuffix(a, "*")
}

func (o *opaclient) notWildcard(a string) bool {
	return !o.wildcard(a)
}

func (o *opaclient) wildcardMatch(a, b string) bool {
	return strings.HasPrefix(a, strings.TrimSuffix(b, "*"))
}

// Matching helpers for resources
func (o *opaclient) resourceMatches(inp, stored string) bool {
	if o.noVariables(stored) && o.notWildcard(stored) {
		return inp == stored
	} else if o.noVariables(stored) && o.wildcard(stored) {
		return o.wildcardMatch(inp, stored)
	} // ... (More conditions for variable expansion etc.)
	return false
}

// Fields match helper
func (o *opaclient) fieldsMatches(inp, stored []string) bool {
	if len(stored) == 1 && o.wildcard(stored[0]) {
		return true
	}

	for _, i := range inp {
		found := false
		for _, s := range stored {

			if i == s {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (o *opaclient) hasFields(fields []string, permission opa.Permission) bool {
	statementFields := permission.Statement.Fields
	return o.fieldsMatches(fields, statementFields)
}

func (o *opaclient) actionMatches(inp, stored string) bool {
	if o.notWildcard(stored) {
		return inp == stored
	}

	inpSplit := strings.Split(inp, ":")
	storedSplit := strings.Split(stored, ":")

	if o.wildcard(stored) {
		switch len(storedSplit) {
		case 2:
			if storedSplit[0] == inpSplit[0] && storedSplit[1] == "*" {
				return true
			}
		case 3:
			if storedSplit[0] == inpSplit[0] && storedSplit[1] == inpSplit[1] && storedSplit[2] == "*" {
				return true
			}
			if storedSplit[0] == inpSplit[0] && storedSplit[1] == "*" && storedSplit[2] == inpSplit[2] {
				return true
			}
		}
	}

	return false
}

func (o *opaclient) hasAction(action string, permission opa.Permission) bool {
	statementAction := permission.Statement.Action
	return o.actionMatches(action, statementAction)
}
func (o *opaclient) hasResource(resource string, permission opa.Permission) bool {
	statementResource := permission.Statement.Resource
	return o.resourceMatches(resource, statementResource)
}
