    # Scenario for wallet recurring payment initialization
Feature: Wallet Recurring Payment
    As a system administrator
            I want to process recurring wallet payments automatically
                So that wallet-based subscriptions can be renewed without customer intervention

    Background:
        Given a merchant with an active wallet system
            And the wallet payment method "Wallet" is active and supports recurring payments
            And customers have sufficient wallet balance for recurring payments
            And the product has the following subscription plans:
                | name         | description                      | amount | frequency | frequency_interval | recurring_cycle | surcharge_merchant |
                | Basic Plan   | Basic wallet subscription plan   | 50.00  | MONTH     | 1                  | 12              | NO                 |
                | Premium Plan | Premium wallet subscription plan | 100.00 | MONTH     | 1                  | 6               | NO                 |

    Scenario: System should process wallet recurring payments automatically
        Given 2 customers with active wallet subscriptions from the above plans with successful first payments
            And the next payment time has reached for these subscriptions
        When the recurring payment process is initiated
        Then payment intents should be created for all wallet subscriptions
            And the customer wallet balances should be debited correctly
            And the merchant wallet balance should be credited with the subscription amounts
            And the subscription statuses should remain "ACTIVE"
