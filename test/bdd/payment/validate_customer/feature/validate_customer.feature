Feature: Validate  customer concsent

    As a customer
    I want to validate my consent
    So that I can be sure that my consent is valid

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |


    @Passed
    Scenario: User should successfully validate his consent
        Given I have pending payment request
            | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status_code | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING     | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
        And I have Select Payment Method and Bank
            | payment_method   | payment_platform   | method_type   |
            | <payment_method> | <payment_platform> | <method_type> |
        And I have enter my consent to pay
            | account_number   |
            | <account_number> |
        When I send request to validate my consent
        Then My Consent should be validated successfully


        Examples:
            | payment_method | payment_platform | method_type | account_number |
            | AMHARA_BANK    | WEB              | BANK        | 10002929292977 |
            | ZEMEN          | WEB              | BANK        | 10002929292977 |


    @Failed
    Scenario: User should not validate his consent with invalid account number
        Given I have pending payment request
            | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status_code | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING     | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
        And I have Select Payment Method and Bank
            | payment_method   | payment_platform   | method_type   |
            | <payment_method> | <payment_platform> | <method_type> |
        And I have enter my consent to pay
            | account_number   |
            | <account_number> |
        When I send request to validate my consent
        Then My Consent should not be validated successfully
        And I should see error message "<error_message>"

        Examples:
            | payment_method | payment_platform | method_type | account_number | error_message              |
            | AMHARA_BANK    | WEB              | BANK        |                | account number is required |
            | ZEMEN          | WEB              | BANK        |                | account number is required |
