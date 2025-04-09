Feature: Update merchant bank account
    As a user
    I want to update merchant's bank accounts
    So that a merchant manipulate the account details

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456789 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are multiple bank options available
            | bank          |
            | CBE ,TELEBIRR |
        And the merchant added a bank account number
            | bank | account_number  | status | default_account |
            | CBE  | 100076238168836 | ACTIVE | YES             |
        And I am logged in as a merchant user
        And I have the "update-merchant-bank-account" permission

    Scenario: Update the account details successfully
        Given i want to update the account details
            | status | default_account |
            | ACTIVE | NO              |
        When I send a request to update the account
        Then the request should be Successful

    Scenario: Merchant can only have one default account
        Given I added a new account
            | bank     | account_number |
            | TELEBIRR | 0953136922     |
        And want to update its default account status with "YES"
        When I send a request to update the account
        Then the request should be Successful
        And the other accounts should be inactive


    Scenario:Invalid input
        Given i want to update the account details
            | status   | default_account   |
            | <status> | <default_account> |
        When I send a request to update the account
        Then the request should be fail with error "<message>" message
        Examples:
            | status         | default_account | message                           |
            | ACTIVE         | invalid value   | invalid value for default account |
            | invalid status | YES             | invalid value for status          |