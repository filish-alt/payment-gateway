Feature: Wallet Top-Up
    As a user
    I want to top-up my wallet
    So that I can use the balance for payments

    Background:
        Given The currency "ETB" exist in the system
        And The following payment methods are available
            | name        | web_support | status   | label  | logo           | bill_support | recurring_support | payout_support |
            | TELEBIRR    | YES         | ACTIVE   | wallet | tellebir.svg   | YES          | YES               | YES            |
            | ENAT_BANK   | YES         | INACTIVE | bank   | enat_bank.svg  | YES          | YES               | YES            |
            | ZEMEN_BANK  | NO          | ACTIVE   | bank   | zemen_bank.svg | YES          | YES               | YES            |
            | STRIPE      | YES         | ACTIVE   | wallet | mpesa.svg      | YES          | YES               | YES            |
        And I am logged in with my SSO account

    @Passed
    Scenario: User should successfully initiate and confirm wallet deposit
        Given I have filled the wallet deposit form with:
            | amount | currency | return_url                 | third_party_payment_id | payment_method |
            | 100    | ETB      | https://example.com/return | TP123456789            | TELEBIRR       |
        When I send request to deposit to my wallet
        Then My wallet top-up should be initiated and confirmed successfully
        And The payment status should be set to "PROCESSING"

    @Failed
    Scenario: User should not deposit with non-web supported payment method
         Given I have filled the wallet deposit form with:
            | amount | currency | return_url                 | third_party_payment_id | payment_method |
            | 100    | ETB      | https://example.com/return | TP123456785            | ZEMEN_BANK     |
        When I send request to deposit to my wallet
        Then The system should return an error: "the payment method does not support web payment"

    @Failed
    Scenario: User should not deposit with inactive payment method
        Given I have filled the wallet deposit form with:
            | amount | currency | return_url                 | third_party_payment_id | payment_method |
            | 100    | ETB      | https://example.com/return | TP123456781            | ENAT_BANK      |
        When I send request to deposit to my wallet
        Then The system should return an error: "the payment method is not active"

    @Failed
    Scenario: User should not deposit with unsupported payment provider
        Given I have filled the wallet deposit form with:
           | amount | currency | return_url                 | third_party_payment_id | payment_method |
           | 100    | ETB      | https://example.com/return | TP123456782            | STRIPE         |
        When I send request to deposit to my wallet
        Then The system should return an error: "unsupported payment method for topup"

    @Failed
    Scenario: User should not deposit with missing required fields
        Given I have filled the wallet deposit form with:
           | amount   | currency   | return_url   | third_party_payment_id   | payment_method   |
           | <amount> | <currency> | <return_url> | <third_party_payment_id> | <payment_method> |
        When I send request to deposit to my wallet
        Then The system should return validation error "<error_message>"

     Examples:
         | amount | currency | return_url                 | third_party_payment_id | payment_method | error_message                                    |
         | 0      | ETB      | https://example.com/return | TP123456751            | TELEBIRR       | value must be greater than or equal to 1         |
         | 10.0   | ETB      | invalid return url         | TP123456752            | TELEBIRR       | invalid return url provided                      |
         | 10.0   | ETB      | https://example.com/return | TP123456753            |                | payment method id must be a valid non-empty UUID |
         | 10.0   |          | https://example.com/return | TP123456753            | TELEBIRR       | currency id must be a valid non-empty UUID       |