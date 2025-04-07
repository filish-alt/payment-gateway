Feature: list merchant wallets
    As a merchant
    I want to retrieve all the wallet information
    So that I can view their details

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the following payment methods are available
            | payment_method      |
            | TELEBIRR ,ENAT_BANK |
        And I am logged in as a merchant user with "get-merchant-wallets" permissions

    Scenario: List all GIG wallets for merchant
        Given the merchant has multiple GIG wallets
            | name         | status   |
            | Delivery     | ACTIVE   |
            | Services     | ACTIVE   |
            | Inactive Gig | INACTIVE |
        When I request a list of all GIG wallets
        Then the response should contain 3 wallets
        And 2 wallets should have status ACTIVE
        And 1 wallet should have status INACTIVE