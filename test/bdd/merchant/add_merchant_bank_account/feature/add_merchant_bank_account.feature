Feature: Add merchant bank account
    As a user
    I want to add multiple merchant bank accounts
    So that a merchant can payout to different accounts

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are multiple bank options available
            | bank      |
            | CBE       |
            | TELEBIRR  |
            | Enat Bank |
        And I am logged in as a merchant user
        And I have the "add-merchant-bank-account" permission

    Scenario:Successfully added a new bank account
        Given I want to add a new
            | bank | account_number  |
            | CBE  | 100076238168836 |
        When I send a request to add the account
        Then the request should be Successful
    Scenario:Duplicated bank account
        Given the bank account number is already added
            | bank | account_number  |
            | CBE  | 100076238168836 |
        And I want to add a new
            | bank | account_number  |
            | CBE  | 100076238168836 |
        When I send a request to add the account
        Then the request should be fail with "duplicated bank account" message
    Scenario: Invalid input
        Given I want to add a new
            | bank   | account_number   |
            | <bank> | <account_number> |
        When I send a request to add the account
        Then the request should be fail with error "<message>" message
        Examples:
            | bank        | account_number  | message                    |
            | unsupported | 100076238168836 | unsupported bank           |
            | CBE         |                 | account number is required |