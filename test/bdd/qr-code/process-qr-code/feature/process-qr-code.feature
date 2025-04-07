Feature: Process QR Payment
    As a customer
    I want to scan QR codes to make payments
    So I can pay merchants easily

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        Given the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |

    Scenario: Process QR code payment
        Given a valid QR code exists for the wallet
            | amount | type   |
            | 100.00 | STATIC |
        When I scan the QR code
        Then a payment token should be generated
        And I should be redirected to the payment page with the token
        And the token should be valid for payment
