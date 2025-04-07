Feature: View QR Payment Information
    As a payment app user
    I want to see QR code payment details before paying
    So I can verify the transaction is correct

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |

    Scenario: Get QR code details
        Given a valid QR code exists for the wallet
            | amount | type   |
            | 100.00 | STATIC |
        When I request details for the QR code
        Then the response should contain QR code details
            | field    | expected_value      |
            | wallet   | Delivery            |
            | amount   | 100.00              |
            | merchant | sewasew multi media |
            | type     | STATIC              |
    Scenario: Failed to get QR code details with an expired QR code
        Given a valid QR code exists for the wallet
            | amount | type   | expires_at           |
            | 100.00 | STATIC | 2025-04-02T00:00:00Z |
        When I request details for the QR code
        Then the request should fail with "QR code expired" error