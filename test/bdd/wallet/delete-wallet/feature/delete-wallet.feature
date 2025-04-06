Feature: Wallet Deletion
    As a merchant
    I want to delete wallets
    So that I can manage my wallet structure

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has an existing wallet
            | name        | type |
            | GIG Wallet  | GIG  |
            | Main wallet | MAIN |
        And I am logged in as a merchant user with "delete-merchant-wallet" permissions

    Scenario: Successfully delete a wallet
        When I send a DELETE request for the GIG wallet
        Then the wallet should be deleted

    Scenario: Attempt to delete main wallet
        When I send a DELETE request for the main wallet
        Then the request should fail with "cannot delete main wallet" error

    Scenario: Attempt to delete non-existent wallet
        Given the merchant has an existing wallet
            | name        | type |
            | Temp Wallet | GIG  |
        When I send a DELETE request for the GIG wallet
        And I send a DELETE request for the wallet again
        Then the request should fail with "wallet not found" error