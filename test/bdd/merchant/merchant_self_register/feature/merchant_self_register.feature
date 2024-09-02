Feature: Merchant Registration

    As Auser
            I want to register a merchant
                SO That Merchants Can get Access to the system
    Background:
        Given I am logged in as a user

    @Successful
    Scenario: Successful merchant self registration
        Given the user provide the following information:
            | name                | merchant_name | email            | phone_number | address           | tin_number |
            | sewasew multi midia | abebe         | john@example.com | 251955555555 | 123 Main St, City | TIN123456  |
        When the user sends the merchant registration request
        Then the system should create a merchant with the provided information
            And the registered merchant information should be the same as the given information

    @faild
    Scenario: Merchant Registration Should failed
        Given the user provide the following information:
            | name   | email   | phone_number   | address   | merchant_name   | tin_number   |
            | <name> | <email> | <phone_number> | <address> | <merchant_name> | <tin_number> |
        When the user sends the merchant registration request
        Then the system should display error "<message>"

    Examples:
        | name                | merchant_name | email            | phone_number | address                     | tin_number  | message                  |
        |                     | abebe         | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | tin_number1 | name is required         |
        | abebe               | abebe         | johnexample.com  | 251955555555 | Bole, Addis Ababa, Ethiopia | tin_number2 | invalid email provided   |
        | sewasew multi midia | abebe         |                  | 251955555555 | Bole, Addis Ababa, Ethiopia | tin_number3 | email is required        |
        | sewasew multi midia | abebe         | john@example.com |              | Bole, Addis Ababa, Ethiopia | tin_number4 | phone number is required |
