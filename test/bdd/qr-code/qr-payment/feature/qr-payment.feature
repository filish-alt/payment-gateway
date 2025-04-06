Feature: QR Code Payment Processing
    As a payment system user
    I want to process payments via QR codes
    So that I can complete transactions securely

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |

    Scenario: Successful QR code payment
        Given a valid QR code exists for the wallet
            | amount | type   |
            | 100.00 | STATIC |
        When I submit a payment with details
            | phone_number  | reason       |
            | +251911223344 | Test payment |
        Then the payment should be processed successfully

    Scenario: Attempt payment with expired QR code
        Given an expired QR code exists
            | amount | type   | expires_at           |
            | 100.00 | STATIC | 2025-04-02T00:00:00Z |
        When I submit a payment with details
            | phone_number  | reason          |
            | +251911223344 | Expired payment |
        Then the payment should fail with "QR code expired" error

    Scenario: Attempt payment with invalid amount
        Given a valid QR code exists for the wallet
            | type    | expires_at           |
            | DYNAMIC | 2025-04-02T00:00:00Z |
        When I submit a payment with details
            | phone_number  | amount | reason         |
            | +251911223344 | -10.00 | Invalid amount |
        Then the payment should fail with field "amount must be greater than or equal to 1" error