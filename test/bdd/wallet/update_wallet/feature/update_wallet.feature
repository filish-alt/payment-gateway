Feature: Update gig wallet
    As a merchant
    I want to update my GIG wallet detail
    So that I can keep my wallet information up to date.

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the following payment methods are available
            | payment_method      |
            | TELEBIRR ,ENAT_BANK |
        And I am logged in as a merchant user with "update-wallet-information" permissions

    Scenario: Update GIG wallet payment channels
        Given the merchant has an existing GIG wallet
            | name     | status | payment_channels |
            | Payments | ACTIVE | TELEBIRR         |
        When I update the wallet's payment channels
            | payment_channels |
            | TELEBIRR         |
            | CARD             |
        Then the wallet should have exactly 2 payment channels
        And the updated channels should match the provided values