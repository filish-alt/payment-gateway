Feature: Wallet Subscription Initial Checkout
    As a Customer with a wallet account
            I want to subscribe to products using my wallet balance
                So that I can enjoy subscription services paid directly from my wallet

    Background:
        Given a merchant with an active wallet system
            And the wallet payment method "Inverse" is active and supports recurring payments
            And the customer has sufficient wallet balance for subscription
            And I have a valid user account secured with PIN "1357"

    Scenario: Successful initial wallet subscription checkout
        Given the product has the following subscription plans:
            | name         | description                      | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Basic Plan   | Basic wallet subscription plan   | 50.00  | MONTH     | 1                  | 12              | NO                 |
            | Premium Plan | Premium wallet subscription plan | 100.00 | MONTH     | 1                  | 6               | NO                 |
            And a customer creates a subscription for "Basic Plan"
        When the customer initiates wallet checkout with sufficient balance
        Then the wallet subscription should be created successfully
            And the subscription status should be "ACTIVE"
            And the wallet balance should be debited correctly
            And the payment intent should be "SUCCEEDED"
                # Note: Since tests use mock accounting client, this step verifies business logic
                # rather than actual accounting balance updates
            And the merchant revenue should be credited correctly
            And the service fees should be calculated properly
            And the subscription payment method should have 1 cycle paid
            And the callback should be sent to the merchant

    Scenario: Wallet subscription checkout with discount code
        Given the product has the following subscription plans:
            | name       | description                    | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Basic Plan | Basic wallet subscription plan | 50.00  | MONTH     | 1                  | 12              | NO                 |
            And a customer creates a subscription for "Basic Plan"
            And there is a valid discount code "SAVE10" with 10.00 value
        When the customer initiates wallet checkout with discount code "SAVE10"
        Then the wallet subscription should be created successfully
            And the final amount should be 40.00 after discount
            And the subscription status should be "ACTIVE"

    Scenario: Failed wallet subscription - insufficient balance
        Given the product has the following subscription plans:
            | name         | description                      | amount  | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Premium Plan | Premium wallet subscription plan | 1000.00 | MONTH     | 1                  | 12              | NO                 |
            And a customer creates a subscription for "Premium Plan"
            And the customer has wallet balance of 50.00
        When the customer initiates wallet checkout expecting failure
        Then the wallet subscription should fail with "insufficient balance" error
            And the subscription status should remain "PENDING"
            And the payment intent should be reverted

    Scenario: Failed wallet subscription - already subscribed
        Given the product has the following subscription plans:
            | name       | description                    | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Basic Plan | Basic wallet subscription plan | 50.00  | MONTH     | 1                  | 12              | NO                 |
            And a customer creates a subscription for "Basic Plan"
            And the customer already has an active wallet subscription for the same plan
        When the customer initiates wallet checkout expecting failure
        Then the wallet subscription should fail with "already subscribed" error
            And the subscription status should be "ACTIVE"

    Scenario: Failed wallet subscription - inactive payment method
        Given the product has the following subscription plans:
            | name       | description                    | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Basic Plan | Basic wallet subscription plan | 50.00  | MONTH     | 1                  | 12              | NO                 |
            And the wallet payment method "Inverse" is inactive
            And a customer creates a subscription for "Basic Plan"
        When the customer initiates wallet checkout expecting failure
        Then the wallet subscription should fail with "wallet payment method is not active" error

    Scenario: Wallet subscription with existing subscription upgrade/downgrade
        Given the product has the following subscription plans:
            | name         | description                      | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
            | Basic Plan   | Basic wallet subscription plan   | 50.00  | MONTH     | 1                  | 12              | NO                 |
            | Premium Plan | Premium wallet subscription plan | 100.00 | MONTH     | 1                  | 12              | NO                 |
            And a customer has an active subscription for "Basic Plan"
            And a customer creates a new subscription for "Premium Plan"
        When the customer initiates wallet checkout for the upgrade
        Then the wallet subscription should be created successfully
            And the old subscription should be automatically cancelled
            And the new subscription status should be "ACTIVE"
            And the old subscription status should be "CANCELLING"
