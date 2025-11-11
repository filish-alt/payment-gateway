package permission

import (
	"net/http"
	"paymentgateway/internal/constant/state"

	"dev.azure.com/2f-capital/go-packages/opa.git"
)

type Permissions string

const (
	ListCustomers                         Permissions = "list-customers"
	CreateMerchant                        Permissions = "create-merchant-account"
	GetMerchantDetail                     Permissions = "get-merchant-detail"
	GetMerchantDetailByTinNumber          Permissions = "get-merchant-detail-by-tin-number"
	GetListOfMerchants                    Permissions = "get-list-of-merchants"
	UpdateMerchant                        Permissions = "update-merchant-detail"
	UpdateMerchantSystem                  Permissions = "system-update-merchant-detail"
	UpdateDiscount                        Permissions = "update-discounts"
	CreatePriceConfig                     Permissions = "create-price-config"
	DeletePriceConfig                     Permissions = "delete-price-config"
	UpdatePriceConfig                     Permissions = "update-price-config"
	CreateProduct                         Permissions = "create-product"
	ListProductPriceList                  Permissions = "list-product-price-list"
	ListProducts                          Permissions = "list-products"
	GetProductDetail                      Permissions = "get-product-detail"
	UpdateProduct                         Permissions = "update-product-detail"
	DeleteProduct                         Permissions = "delete-product"
	CancelUserSubscription                Permissions = "cancel-subscription"
	ListSubscriptions                     Permissions = "list-subscriptions"
	GetSubscriptions                      Permissions = "get-subscriptions-by-id"
	CreateDiscount                        Permissions = "create-discount"
	ListDiscounts                         Permissions = "list-discounts"
	CheckDiscountCodeExists               Permissions = "check-discount-code-exists"
	GetDiscount                           Permissions = "get-discount-detail"
	CreateRole                            Permissions = "create-role"
	ListRoles                             Permissions = "list-role"
	AssignRole                            Permissions = "assign-role"
	AssignAdminRole                       Permissions = "assign-admin-role"
	GetAllPermissions                     Permissions = "get-permissions"
	RevokeRole                            Permissions = "revoke-role"
	UpdateRoles                           Permissions = "update-role"
	GetRoleDetail                         Permissions = "get-role-detail"
	DeleteRole                            Permissions = "delete-role"
	GetUsers                              Permissions = "list-users"
	CreatePaymentIntents                  Permissions = "create-payment-intent"
	AddMerchantBankAccount                Permissions = "add-merchant-bank-account"
	UpdateMerchantBankAccount             Permissions = "update-merchant-bank-account"
	GetPaymentList                        Permissions = "list-payments"
	GetPaymentIntentsDetail               Permissions = "get-payment-intent-detail"
	InitiateTransferRequest               Permissions = "initiate-transfer-request"
	ConfirmTransferRequest                Permissions = "confirm-transfer-request"
	AddConfig                             Permissions = "add-config"
	GetConfigs                            Permissions = "get-configs"
	CreatePaymentProviderConfig           Permissions = "create-payment-provider-config"
	InviteUser                            Permissions = "invite-user-by-phone"
	GetUserByPhone                        Permissions = "get-user-by-phone"
	CreatePartnerMerchant                 Permissions = "create-partner-merchant"
	ApprovePartnership                    Permissions = "approve-partnership"
	GenerateMerchantKey                   Permissions = "generate-merchant-key"
	RevokeMerchantKey                     Permissions = "revoke-merchant-key"
	GenerateMerchantPaymentKey            Permissions = "generate-merchant-payment-key"
	ListMerchantKeys                      Permissions = "list-merchant-keys"
	ListMerchantPaymentKeys               Permissions = "list-merchant-payment-keys"
	DeleteMerchantKey                     Permissions = "delete-merchant-key"
	DeleteMerchantPaymentKey              Permissions = "delete-merchant-payment-key"
	CreateGigWallet                       Permissions = "create-gig-wallet"
	GetWallet                             Permissions = "get-wallet-information"
	UpdateWallet                          Permissions = "update-wallet-information"
	GetMerchantWallets                    Permissions = "get-merchant-wallets"
	CreateQRCode                          Permissions = "create-wallet-qr-code"
	UpdateQRCode                          Permissions = "update-qr-code"
	DeleteWallet                          Permissions = "delete-merchant-wallet"
	DeleteQRCode                          Permissions = "delete-qr-code"
	TriggerCallback                       Permissions = "trigger-callback"
	GetCallbackList                       Permissions = "get-callbacks-list"
	GetCallbackHistoryList                Permissions = "get-callback-history-list"
	ListActivityLogs                      Permissions = "list-activity-logs"
	WalletTransfer                        Permissions = "wallet-to-wallet-transfer"
	UploadAsset                           Permissions = "upload-asset"
	GetTransactionsList                   Permissions = "get-transactions-list"
	ViewDashboardOverview                 Permissions = "view-dashboard-overview"
	CreatePaymentLink                     Permissions = "create-payment-link"
	GetPaymentLink                        Permissions = "get-payment-link"
	ListPaymentLinks                      Permissions = "list-payment-links"
	UpdatePaymentLink                     Permissions = "update-payment-link"
	GetPaymentLinkStats                   Permissions = "get-payment-link-stats"
	CreateEphemeralQR                     Permissions = "create-ephemeral-qr"
	ListPaymentIntentsWithDetailsMerchant Permissions = "list-payment-intents-details-merchant"
)

func GetPermissions(authDomains state.AuthDomains) map[Permissions][]opa.RegisterPermission {
	return map[Permissions][]opa.RegisterPermission{
		ListCustomers: {
			{
				Name:        "List All Customers",
				Description: "Allows listing all customers in the system",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:customers:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		CreateMerchant: {
			{
				Name:        "Create Merchant Account",
				Description: "Allows creating a new merchant account",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:merchants:create",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.System.ID,
				},
			},
		},
		GetMerchantDetail: {
			{
				Name:        "Get Merchant Details",
				Description: "Allows retrieving details of a specific merchant",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:merchants:details",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.System.ID,
					authDomains.Merchant.ID,
				},
			},
		},
		GetMerchantDetailByTinNumber: {
			{
				Name:        "Get Merchant Details by tin number",
				Description: "Allows retrieving details of a specific merchant by tin number",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:merchants:details",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		GetListOfMerchants: {
			{
				Name:        "Get List Of Merchants",
				Description: "Allows retrieving list of merchants",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:merchants:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.System.ID,
				},
			},
		},
		UpdateMerchant: {
			{
				Name:        "Update Merchant Details",
				Description: "Allows updating details of a specific merchant",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:merchants:update",
					Fields: []string{"name", "email", "phone_number",
						"address", "merchant_name", "license_document", "license_number",
						"tin_number", "logo", "recurring", "callback_url", "detail",
						"return_url", "callback_url"},
					Effect: opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		UpdateMerchantSystem: {
			{
				Name:        "Update Merchant Details",
				Description: "Allows updating details of a specific merchant",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:merchants:update",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.System.ID,
				},
			},
		},
		UpdateDiscount: {
			{
				Name:        "Update Discount Details",
				Description: "Allows updating details of a specific Discount",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:discounts:update",
					Fields:   []string{"*"},
					// Fields: []string{"status", "price_ids", "payment_method_ids", "max_budget",
					// 	"max_redemption", "max_redemption_per_user", "effective_to", "effective_from"},
					Effect: opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreatePriceConfig: {
			{
				Name:        "Create Price List for Product",
				Description: "Allows creating a price list for a specific product",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:price-configs:create",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		DeletePriceConfig: {
			{
				Name:        "Delete Price from Price List",
				Description: "Allows deleting a price from the price list of a specific product",
				Statement: opa.Statement{
					Action:   http.MethodDelete,
					Resource: "payment-gateway:price-configs:delete",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		UpdatePriceConfig: {
			{
				Name:        "Update Price from Price List",
				Description: "Allows updating a price from the price list of a specific product",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:price-configs:update",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreateProduct: {
			{
				Name:        "Create Product",
				Description: "Allows creating a new product",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:products:create",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ListProducts: {
			{
				Name:        "List All Products",
				Description: "Allows listing all products",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:products:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.System.ID,
					authDomains.Merchant.ID,
				},
			},
		},
		GetPaymentList: {
			{
				Name:        "List All payments",
				Description: "Allows listing all payments",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-intents:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		ListDiscounts: {
			{
				Name:        "List All Discounts",
				Description: "Allows listing all discounts",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:discounts:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetDiscount: {
			{
				Name:        "Get Discount Detail",
				Description: "Allows getting discount details",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:discounts:details",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		CheckDiscountCodeExists: {
			{
				Name:        "Check Discount Code Exists",
				Description: "Allows checking if a discount code exists",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:discounts:check-code-exists",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ListProductPriceList: {
			{
				Name:        "List All Product prices",
				Description: "Allows listing all product prices",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:prices:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetProductDetail: {
			{
				Name:        "Get Product Details",
				Description: "Allows retrieving details of a specific product",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:products:get",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		UpdateProduct: {
			{
				Name:        "Update Product",
				Description: "Allows updating details of a specific product",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:products:update",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		DeleteProduct: {
			{
				Name:        "Delete Product",
				Description: "Allows deleting a specific product",
				Statement: opa.Statement{
					Action:   http.MethodDelete,
					Resource: "payment-gateway:products:delete",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CancelUserSubscription: {
			{
				Name:        "Cancel Subscription",
				Description: "Allows canceling a subscription",
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:subscriptions:cancel",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ListSubscriptions: {
			{
				Name:        "List Subscriptions",
				Description: "Allows listing subscriptions",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:subscriptions:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetSubscriptions: {
			{
				Name:        "Get Subscription Details",
				Description: "Allows getting subscription details",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:subscriptions:details",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		WalletTransfer: {
			{
				Name:        "Transfer balance between wallets",
				Description: "Allows to transfer balance between wallets",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:wallets:transfer",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreateDiscount: {
			{
				Name:        "Create Discount",
				Description: "Allows Creating Discount",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:subscriptions:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreateRole: {
			{
				Name:        "create role",
				Description: "creates a new role",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:roles:create",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		ListRoles: {
			{
				Name:        "get all roles",
				Description: "Allows returning all the roles that are available",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:roles:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
			},
		},
		AssignRole: {
			{
				Name:        "assign role to user",
				Description: "Allows assigning a role to a user",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:roles:assign",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		AssignAdminRole: {
			{
				Name:        "assign admin role",
				Description: "Allows assigning an admin to a merchant",
				Domains: []string{
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:roles:assign-admin-role",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
			},
		},
		GetAllPermissions: {
			{
				Name:        "get all permissions",
				Description: "returns all permissions within the tenant the user is in",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:permissions:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
			},
		},
		RevokeRole: {
			{
				Name:        "revoke role",
				Description: "revoke user role",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:roles:revoke",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
			},
		},
		UpdateRoles: {
			{
				Name:        "update role",
				Description: "Allows updating a role permissions",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodPatch,
					Resource: "payment-gateway:roles:update",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
			},
		},
		GetRoleDetail: {
			{
				Name:        "get role details",
				Description: "Allows access to the role details",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Fields:   []string{"*"},
					Effect:   opa.Allow,
					Resource: "payment-gateway:roles:get-role-detail",
				},
			},
		},
		DeleteRole: {
			{
				Name:        "delete role",
				Description: "deletes a role",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:roles:delete",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetUsers: {
			{
				Name:        "get-users",
				Description: "Get a list of users",
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Effect:   opa.Allow,
					Resource: "payment-gateway:users:list",
					Fields:   []string{"*"},
				},
			},
		},
		CreatePaymentIntents: {
			{
				Name:        "create-payment-intents",
				Description: "Allows you to create a payment intent",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:payment-intents:create-payment-intents",
					Action:   http.MethodPost,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		GetPaymentIntentsDetail: {
			{
				Name:        "get-payment-intents",
				Description: "Allows you to get a payment intent",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:payment-intents:get-payment-intents",
					Action:   http.MethodGet,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},

		AddMerchantBankAccount: {
			{
				Name:        "Add merchant bank account",
				Description: "Add a new merchant bank account",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:merchants:add-account",
					Action:   http.MethodPost,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		UpdateMerchantBankAccount: {
			{
				Name:        "Update merchant's bank account",
				Description: "Allows updating details of a specific merchant bank account",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:merchants:update-account",
					Action:   http.MethodPatch,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		InitiateTransferRequest: {
			{
				Name:        "Initiate Transfer Request",
				Description: "Allows you to initiate a transfer request to another account",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:transfers:initiate-transfer",
					Action:   http.MethodPost,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ConfirmTransferRequest: {
			{
				Name:        "Confirm Transfer Request",
				Description: "Allows you to confirm a transfer request to another account",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:transfers:confirm-transfer",
					Action:   http.MethodPatch,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		AddConfig: {
			{
				Name:        "Add Config",
				Description: "Allows you to add a config",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:configs:add-config",
					Action:   http.MethodPost,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.System.ID,
				},
			},
		},

		GetConfigs: {
			{
				Name:        "get Configs",
				Description: "Allows you to get a configs",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:configs:get-configs",
					Action:   http.MethodGet,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.System.ID,
				},
			},
		},
		CreatePaymentProviderConfig: {
			{
				Name:        "create payment provider config",
				Description: "Allows you to create payment provider configs",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Resource: "payment-gateway:merchants:add-payment-provider-configs",
					Action:   http.MethodPost,
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		GetUserByPhone: {
			{
				Name:        "get user by phone",
				Description: "Allows to search a user using his/her phone number.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:users:get-user-by-phone",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID, authDomains.System.ID},
			},
		},
		InviteUser: {
			{
				Name:        "Invite Users",
				Description: "Allows to Invite a user using his/her phone number.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:users:invite-user-by-phone",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		CreatePartnerMerchant: {
			{
				Name:        "create partner merchant",
				Description: "Allows to create partner merchant.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:merchants:create-partner-merchant",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		ApprovePartnership: {
			{
				Name:        "approve partnership",
				Description: "Allows to approve partnership with parent merchant.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPatch,
					Resource: "payment-gateway:merchants:approve-partnership",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		GenerateMerchantKey: {
			{
				Name:        "generate merchant key",
				Description: "Allows to generate merchant key.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:merchants:generate-merchant-key",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		RevokeMerchantKey: {
			{
				Name:        "revoke merchant key",
				Description: "Allow to revoke merchant key",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:merchants:revoke-merchant-key",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		GenerateMerchantPaymentKey: {
			{
				Name:        "generate merchant payment key",
				Description: "Allows to generate merchant payment key.",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:merchants:generate-merchant-payment-key",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		ListMerchantKeys: {
			{
				Name:        "list merchant keys",
				Description: "Allows listing all merchant keys",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:merchant-keys:list",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		ListMerchantPaymentKeys: {
			{
				Name:        "list merchant payment keys",
				Description: "Allows listing all merchant payment keys",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:merchant-payment-keys:list",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		DeleteMerchantKey: {
			{
				Name:        "Delete Merchant key",
				Description: "Allows deleting a specific merchant key",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:merchant-keys:delete",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		DeleteMerchantPaymentKey: {
			{
				Name:        "Delete Merchant Payment key",
				Description: "Allows deleting a specific merchant payment key",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:merchant-payment-keys:delete",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},

		CreateGigWallet: {
			{
				Name:        "Create gig wallet",
				Description: "Allows to create gig wallet",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:wallets:create-gig-wallet",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		UpdateWallet: {
			{
				Name:        "Update wallet information",
				Description: "Allows to update wallet information",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPatch,
					Resource: "payment-gateway:wallets:update-wallet-information",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		DeleteWallet: {
			{
				Name:        "Delete merchant wallet",
				Description: "Allows to delete merchant wallet",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:wallets:delete-merchant-wallet",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		DeleteQRCode: {
			{
				Name:        "Delete QR code",
				Description: "Allows to delete wallet's QR code",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodDelete,
					Resource: "payment-gateway:wallets:delete-qr-code",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID},
			},
		},
		GetMerchantWallets: {
			{
				Name:        "Get merchant wallets list",
				Description: "Allows to get all the merchant wallets detail",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:wallets:wallet-list",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID, authDomains.System.ID},
			},
		},
		GetWallet: {
			{
				Name:        "Get wallet details",
				Description: "Allows retrieving details of a specific wallet",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:wallets:get",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		CreateQRCode: {
			{
				Name:        "Create qr code for wallet",
				Description: "Allows creating a qr code for merchant wallet",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:wallets:create-qr-code",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		UpdateQRCode: {
			{
				Name:        "Update qr code",
				Description: "Allows updating QR code properties",
				Statement: opa.Statement{
					Action:   http.MethodPut,
					Resource: "payment-gateway:wallets:update-qr-code",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		TriggerCallback: {
			{
				Name:        "tigger callback",
				Description: "Allows to trigger callback",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:callbacks:trigger-callback",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetCallbackList: {
			{
				Name:        "get callbacks list",
				Description: "Allows to get callbacks list",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:callbacks:get-callbacks-list",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		GetCallbackHistoryList: {
			{
				Name:        "get callback history list",
				Description: "Allows to get callback history list",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:callbacks:get-callback-history-list",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
		ListActivityLogs: {
			{
				Name:        "list activity logs",
				Description: "Allows listing all activity logs",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:activity-logs:list",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID, authDomains.System.ID},
			},
		},
		UploadAsset: {
			{
				Name:        "upload asset",
				Description: "Allows uploading an asset",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodPost,
					Resource: "payment-gateway:assets:upload",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID, authDomains.System.ID},
			},
		},
		GetTransactionsList: {
			{
				Name:        "get transactions list",
				Description: "Allows to get transactions list",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:transactions:get-transactions-list",
					Fields:   []string{"*"},
				},
				Domains: []string{authDomains.Merchant.ID, authDomains.System.ID},
			},
		},
		ViewDashboardOverview: {
			{
				Name:        "View Dashboard Overview",
				Description: "Allows viewing Dashboard overview",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:dashboard:view",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreatePaymentLink: {
			{
				Name:        "Create Payment Link",
				Description: "Allows creating payment link",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-links:create",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		GetPaymentLink: {
			{
				Name:        "Get Payment Link",
				Description: "Allows viewing payment link details",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-links:get",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ListPaymentLinks: {
			{
				Name:        "List Payment Links",
				Description: "Allows listing payment links for merchant",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-links:list",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		UpdatePaymentLink: {
			{
				Name:        "Update Payment Link",
				Description: "Allows updating payment link details",
				Statement: opa.Statement{
					Action:   http.MethodPut,
					Resource: "payment-gateway:payment-links:update",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		GetPaymentLinkStats: {
			{
				Name:        "Get Payment Link Statistics",
				Description: "Allows viewing payment link analytics",
				Statement: opa.Statement{
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-links:stats",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		CreateEphemeralQR: {
			{
				Name:        "Create Ephemeral QR Code",
				Description: "Allows creating temporary QR codes for payments",
				Statement: opa.Statement{
					Action:   http.MethodPost,
					Resource: "payment-gateway:ephemeral-qr:create",
					Fields:   []string{"*"},
					Effect:   opa.Allow,
				},
				Domains: []string{
					authDomains.Merchant.ID,
				},
			},
		},
		ListPaymentIntentsWithDetailsMerchant: {
			{
				Name:        "list payment intents detail merchnat",
				Description: "Allows to list payment intentes with details for merchant",
				Statement: opa.Statement{
					Effect:   opa.Allow,
					Action:   http.MethodGet,
					Resource: "payment-gateway:payment-intents:list-payment-intent-details-merchant",
					Fields:   []string{"*"},
				},
				Domains: []string{
					authDomains.Merchant.ID,
					authDomains.System.ID,
				},
			},
		},
	}
}
