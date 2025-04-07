Feature: Create QR Code
    As a merchant
    I want to create QR codes
    So that I can securely receive payments

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        Given the merchant has an existing wallet
            | name     | description       | type |
            | Delivery | For delivery gigs | GIG  |
        And I am logged in as a merchant user with "create-wallet-qr-code" permissions

    Scenario: Create a new QR code
        Given I want to create a new qr code
        When I provide the details
            | wallet   | amount | type    |
            | Delivery | 10     | STATIC  |
            | Delivery |        | DYNAMIC |
        And I submit the qr-code creation request
        Then the QR code should be created successfully

    Scenario: Fail to create qr-code with invalid data
        Given I want to create a new qr code
        When I provide the details
            | wallet   | amount   | type   |
            | <wallet> | <amount> | <type> |
        And I submit the qr-code creation request
        Then the request should fail with "<err_msg>" error
        Examples:
            | wallet   | amount | type         | err_msg                                                  |
            | Delivery | 0      | STATIC       | amount must be greater than or equal to 1                |
            | Delivery | 1      | DYNAMIC      | amount should be zero for dynamic QR codes               |
            | Delivery | 1      | invalid type | invalid qr code type,it must be either DYNAMIC or STATIC |
            | Delivery | 1      |              | qr code type is required                                 |

