Feature: get wallet information
    As a merchant
    I want to retrieve a specific wallet
    So that I can view its details

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the following payment methods are available
            | payment_method      |
            | TELEBIRR ,ENAT_BANK |
        And I am logged in as a merchant user with "get-wallet-information" permissions

    Scenario: Retrieve merchant's wallet details
        Given the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | MAIN |
        When I request the wallet details for wallet "cef6dd6d-9a45-4f76-b43c-db73561e6a14"
        Then the response should contain the wallet information
            | field  | expected_value |
            | type   | MAIN           |
            | name   | Delivery       |
            | status | ACTIVE         |
