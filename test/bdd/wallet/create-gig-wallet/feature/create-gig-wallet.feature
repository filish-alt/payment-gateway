Feature: Create gig wallet
    As a merchant
    I want to create multiple GIG wallets
    So that I can handle different types of financial transactions separately

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the following payment methods are available
            | payment_method      |
            | TELEBIRR ,ENAT_BANK |
        And I am logged in as a merchant user with "create-gig-wallet" permissions

    Scenario: Successfully create a new GIG wallet
        Given I want to create a new wallet
        When I provide the wallet details
            | name     | description       |
            | Delivery | For delivery gigs |
        And I select available payment channels
            | payment_channels |
            | TELEBIRR         |
        And I submit the wallet creation request
        Then the wallet should be created successfully
        And the response should contain wallet details
            | field     | expected_value |
            | type      | GIG            |
            | status    | ACTIVE         |
            | wallet_id | not empty      |

    Scenario: Fail to create wallet with invalid data
        Given I want to create a new wallet
        When I provide the wallet details
            | name   | description   |
            | <name> | <description> |
        And I submit the wallet creation request
        Then the request should fail with "<err_msg>" error
        Examples:
            | name    | description    | err_msg                 |
            |         | Invalid wallet | name is required        |
            | Invalid |                | description is required |
