Feature: Initiate Transfer request
    As a user
    I want to create transfer requests
    So that I can send money to recipients

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are multiple bank options available
            | bank                     |
            | CBE  ,TELEBIRR,Enat Bank |
        And I am logged in as a merchant user
        And I have the "initiate-transfer-request" permission

    Scenario: Successfully create a tranfer request from an external merchant
        Given i want Initiate a transfer request
            | recipient_name | recipient_account | bank_identifier | transfer_amount | payment_reference | return_url                 | callback_url                 |
            | abebe          | 100078648242834   | CBE             | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback |
        And I click on submit transfer
        Then A new transfer request should be created
        And I should receive my requests detail

    Scenario: Successfully create a tranfer request from the merchant dashboard
        Given i want Initiate a transfer request
            | recipient_name | recipient_account | bank_identifier | transfer_amount | payment_reference | return_url                 | callback_url                 |
            | abebe          | 100078648242834   | CBE             | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback |
        And I submit my transfer request
        Then A new transfer request should be created
        And I should receive my requests detail

    Scenario: Invalid input
        Given i want Initiate a transfer request
            | recipient_name   | recipient_account   | bank_identifier   | transfer_amount   | payment_reference   | return_url   | callback_url   |
            | <recipient_name> | <recipient_account> | <bank_identifier> | <transfer_amount> | <payment_reference> | <return_url> | <callback_url> |
        And I click on submit transfer
        Then the request should be fail with error "<message>" message
        Examples:
            | recipient_name | recipient_account | bank_identifier | transfer_amount | payment_reference | return_url                 | callback_url                 | message                                  |
            |                | 100078648242834   | CBE             | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback | recipient_name is required               |
            | abebe          |                   | CBE             | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback | recipient_account is required            |
            | abebe          | 100078648242834   |                 | 100             | 766tshdajh        | https://example.com/return | https://example.com/callback | unsupported bank code                    |
            | abebe          | 100078648242834   | CBE             | 0.0             | 766tshdajh        | https://example.com/return | https://example.com/callback | value must be greater than or equal to 1 |
            | abebe          | 100078648242834   | CBE             | 100             |                   | https://example.com/return | https://example.com/callback | payment_reference is required            |
