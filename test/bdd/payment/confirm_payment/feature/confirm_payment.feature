Feature: Confirm Payment
    As a user
    I want to confirm payment
    So that I can process my payment request

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

    @Passed
    Scenario: User should successfully confirm payment
        Given I have filled payment request form
            | amount | currency | merchant            | bill_ref_no | return_url                 | callback_url                | status  | split_bill | description         | full_name    | phone_number | email           |
            | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com |
        And I have Select Payment Method and Bank
            | payment_method   | payment_platform   | method_type   | account_number   | otp   |
            | <payment_method> | <payment_platform> | <method_type> | <account_number> | <otp> |
        When I send request to confirm payment
        Then My Payment should be confirmed successfully
        And The Payment status should be changed to "<status>"

        Examples:
            | payment_method | payment_platform | method_type | account_number | otp    | status     |
            | ENAT_BANK      | WEB              | BANK        |                |        | PROCESSING |
            | AMHARA_BANK    | WEB              | BANK        | 10002929292977 | 12345  | SUCCEEDED  |
            | MPESA          | SDK              | BANK        |                |        | PROCESSING |
            | ZEMEN          | SDK              | BANK        | 10002929292977 | 123456 | PROCESSING |
            | TELEBIRR       | WEB              | BANK        |                |        | PROCESSING |
            | AWASH          | WEB              | BANK        |                |        | PROCESSING |


    # @Failed
    # Scenario: User should not confirm payment with invalid payment request
    #     Given I have filled payment request form
    #         | amount   | currency   | merchant   | bill_ref_no   | return_url   | call_back_url   | status   | split_bill   | description   | full_name   | phone_number   | email   |
    #         | <amount> | <currency> | <merchant> | <bill_ref_no> | <return_url> | <call_back_url> | <status> | <split_bill> | <description> | <full_name> | <phone_number> | <email> |
    #     And I have Select Payment Method and Bank
    #         | payment_method   | payment_platform   | method_type   | account_number   | otp   |
    #         | <payment_method> | <payment_platform> | <method_type> | <account_number> | <otp> |
    #     When I send request to confirm payment
    #     Then The payment request should be Failed
    #     And I should get error message "<message>"

    #     Examples:
    #         | payment_method | payment_platform | otp  | account_number | method_type | amount | currency | merchant            | bill_ref_no | return_url                 | call_back_url                | status  | split_bill | description         | full_name    | phone_number | email           | message                                    |
    #         |                | WEB              |      |                | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | payment method cannot be null              |
    #         | ENAT_BANK      |                  |      |                | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | payment platform is required               |
    #         | ENAT_BANK      | test             |      |                | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | payment platform must be either WEB or SDK |
    #         | AMHARA_BANK    | WEB              | 1234 |                | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | account number is required                 |
    #         | AMHARA_BANK    | WEB              |      | 1234567890     | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | otp is required                            |
    #         | ZEMEN          | SDK              |      | 1234098765     | BANK        | 100    | ETB      | sewasew multi midia | 123123      | https://example.com/return | https://example.com/callback | PENDING | YES        | test payment intent | abebe kebede | 251951109000 | abebe@gmail.com | otp is required                            |
