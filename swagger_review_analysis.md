# Swagger Documentation Review Analysis

## Summary of Routing vs Swagger Documentation

### Analysis Method
I've analyzed your routing configuration from `/internal/glue/routing` and compared it with the swagger documentation in the handlers from `/internal/handler/rest`. The routing system uses domain-based routing with the following patterns:

- **System Domain**: `/system/{route}`
- **Merchant Domain**: `/merchants/{merchant_id}/{route}` 
- **User Domain**: `/{route}` (direct path)
- **Internal Domain**: `/internal/{route}`
- **Checkout Domain**: `/checkout/{route}`

## Critical Issues Found

### 1. Merchant Domain - Multiple Route Patterns Missing

**Handler: merchant.go**

#### Issues:
1. **CreateMerchant** - Missing User domain route
   - Routing: System (`POST /system/merchants`) + User (`POST /merchants`) 
   - Swagger: Only has System domain route `@Router /system/merchants [post]`
   - **Missing**: `@Router /merchants [post]` for User domain

2. **UpdateMerchantDetails** - Missing domain-specific paths
   - Routing: Merchant (`PATCH /merchants/{merchant_id}`) + System (`PATCH /system/merchants/{merchant_id}`)
   - Swagger: Has both paths but wrong format - `@Router /merchants/{merchant_id} [patch]` and `@Router /system/merchants/{merchant_id} [patch]`
   - **Issue**: First route should be just `/` for merchant domain (no merchant_id in path)

3. **GetMerchant** - Missing Internal domain route
   - Routing: System (`GET /system/merchants/{merchant_id}`) + Merchant (`GET /merchants/{merchant_id}`) + Internal (`GET /internal/merchant_detail`)
   - Swagger: Has first two but missing Internal route
   - **Missing**: `@Router /internal/merchant_detail [get]`

4. **GetMerchantByTinNumber** - Missing Internal domain route  
   - Routing: Merchant (`GET /merchants/{merchant_id}/tin_number/{tin_number}`) + Internal (`GET /internal/merchants/tin_number/{tin_number}`)
   - Swagger: Only has Merchant domain routes
   - **Missing**: `@Router /internal/merchants/tin_number/{tin_number} [get]`

5. **AddMerchantBankAccountAccount** - Wrong path format
   - Routing: Merchant domain with path `accounts`
   - Swagger: `@Router /merchants/{merchant_id}/accounts [post]`
   - **Issue**: Should be `/accounts` (merchant domain auto-prefixes merchant_id)

6. **UpdateMerchantBankAccount** - Wrong path format
   - Routing: Merchant domain with path `accounts/:id`
   - Swagger: `@Router /merchants/{merchant_id}/accounts/{id} [patch]`  
   - **Issue**: Should be `/accounts/{id}` (merchant domain auto-prefixes merchant_id)

7. **GenerateMerchantKey** - Wrong path format
   - Routing: Merchant domain with path `/generate_key`
   - Swagger: `@Router /merchants/{merchant_id}/generate_key [post]`
   - **Issue**: Should be `/generate_key` (merchant domain auto-prefixes merchant_id)

8. **GetMerchantKeysList** - Wrong path format
   - Routing: Merchant domain with path `/merchant_keys`
   - Swagger: `@Router /merchants/{merchant_id}/merchant_keys [get]`
   - **Issue**: Should be `/merchant_keys` (merchant domain auto-prefixes merchant_id)

9. **GetMerchantPaymentKeysList** - Wrong path format
   - Routing: Merchant domain with path `/merchant_payment_keys`
   - Swagger: `@Router /merchants/{merchant_id}/merchant_payment_keys [get]`
   - **Issue**: Should be `/merchant_payment_keys` (merchant domain auto-prefixes merchant_id)

10. **DeleteMerchantKey** - Wrong path format
    - Routing: Merchant domain with path `/merchant_keys/:id`
    - Swagger: `@Router /merchants/{merchant_id}/merchant_keys/{id} [delete]`
    - **Issue**: Should be `/merchant_keys/{id}` (merchant domain auto-prefixes merchant_id)

11. **DeleteMerchantPaymentKey** - Wrong path format
    - Routing: Merchant domain with path `/merchant_payment_keys/:id`
    - Swagger: `@Router /merchants/{merchant_id}/merchant_payment_keys/{id} [delete]`
    - **Issue**: Should be `/merchant_payment_keys/{id}` (merchant domain auto-prefixes merchant_id)

### 2. Partner Merchant Handler Issues

**Handler: partner_merchant.go**

#### Issues:
1. **CreatePartnerMerchant** - Missing Internal domain route
   - Routing: Merchant (`POST /merchants/{merchant_id}/create_partner_merchant`) + Internal (`POST /internal/create_partner_merchant`)
   - Swagger: Has both but wrong format for merchant domain
   - **Issues**: 
     - Merchant route should be `/create_partner_merchant` 
     - Missing proper Internal route documentation

2. **ApprovePartnership** - Wrong path format
   - Routing: Merchant domain with path `/approve_partnership/:partnership_id`
   - Swagger: `@Router /merchants/{merchant_id}/approve_partnership/{partnership_id} [patch]`
   - **Issue**: Should be `/approve_partnership/{partnership_id}` (merchant domain auto-prefixes merchant_id)

### 3. User Domain Issues

**Handler: user.go**

#### Issues:
1. **AssignRole** - Missing System domain route
   - Routing: System (`POST /system/users/:id/roles`) + Merchant (`POST /merchants/{merchant_id}/users/{id}/roles`)
   - Swagger: Has both routes but path format issues
   - **Issues**: 
     - System route correct: `/system/users/:id/roles`
     - Merchant route should show proper param format: `/merchants/{merchant_id}/users/{id}/roles`

2. **RevokeRole** - Missing System domain route  
   - Routing: System (`PATCH /system/users/:id/roles`) + Merchant (`PATCH /merchants/{merchant_id}/users/{id}/roles`)
   - Swagger: Has both routes but path format issues
   - **Issues**: Same as AssignRole

3. **GetUsers** - Missing System domain route
   - Routing: Merchant (`GET /merchants/{merchant_id}/users`) + System (`GET /system/users`)
   - Swagger: Only has Merchant route
   - **Missing**: `@Router /system/users [get]`

4. **GetUserByPhone** - Missing routes and wrong format
   - Routing: System (`GET /system/users/phone/:phone`) + Merchant (`GET /merchants/{merchant_id}/users/phone/:phone`)
   - Swagger: Has System and some others but inconsistent
   - **Issues**: 
     - Missing Merchant domain route
     - Extra routes not in routing config

### 4. Auth Domain Issues

**Handler: auth.go**

#### Issues:
1. **Token** - Missing multiple domain routes
   - Routing: User (`POST /auth/token`) + Merchant (`POST /merchants/{merchant_id}/auth/token`) + System (`POST /system/auth/token`) + Internal (`POST /internal/auth/token`)
   - Swagger: Only has `/auth/token [post]`
   - **Missing**: 3 additional domain-specific routes

## Recommendations

### 1. Immediate Fixes Needed

1. **Fix Merchant Domain Path Formats**: Remove redundant `/merchants/{merchant_id}` prefix from swagger docs for merchant domain routes
2. **Add Missing Routes**: Add all missing domain-specific routes to swagger documentation
3. **Standardize Parameter Format**: Use consistent parameter naming (`{id}` vs `:id`)

### 2. Systematic Review Process

1. **Create Route Mapping Script**: Develop a script to automatically extract all routes from routing files
2. **Cross-Reference Validation**: Compare extracted routes with swagger documentation
3. **Automated Testing**: Set up tests to verify all documented routes actually exist

### 3. Documentation Standards

1. **Domain-Specific Documentation**: Ensure each handler method documents ALL domain routes it serves
2. **Consistent Tagging**: Use consistent tags across similar functionality
3. **Parameter Documentation**: Ensure all path parameters are properly documented

## Next Steps

1. Fix the critical path format issues in merchant domain handlers
2. Add missing routes for all domains  
3. Verify authentication requirements match between routing and swagger docs
4. Consider creating a validation script to catch these issues automatically

This analysis shows significant discrepancies between your routing configuration and swagger documentation that need immediate attention to ensure API documentation accuracy.
