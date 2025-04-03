Feature: Merchant Registration
    As Auser
    I want to register a merchant
    SO that merchants can get access to the system

    Background:
        Given I am logged in as a user

    @successful
    Scenario: Successful merchant self registration
        Given the user provide the following information:
            | name                | merchant_name | email            | phone_number | address                     | tin_number |
            | Sewasew Multi Media | abebe         | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | 0123456789 |
        When the user sends the merchant registration request
        Then the system should create a merchant with the provided information
        And the registered merchant information should be the same as the given information

    @validation
    Scenario Outline: Merchant registration validation
        Given the user provide the following information:
            | name   | email   | phone_number   | address   | merchant_name   | tin_number   |
            | <name> | <email> | <phone_number> | <address> | <merchant_name> | <tin_number> |
        When the user sends the merchant registration request
        Then the system should display error "<message>"

    Examples: Required fields
        | name                | merchant_name | email            | phone_number | address                     | tin_number | message                   |
        |                     | abebe         | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | 0123456789 | name is required          |
        | Sewasew Multi Media |               | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | 0123456789 | merchant name is required |
        | Sewasew Multi Media | abebe         |                  | 251955555555 | Bole, Addis Ababa, Ethiopia | 0123456789 | email is required         |
        | Sewasew Multi Media | abebe         | john@example.com |              | Bole, Addis Ababa, Ethiopia | 0123456789 | phone number is required  |
        | Sewasew Multi Media | abebe         | john@example.com | 251955555555 |                             | 0123456789 | address is required       |
        | Sewasew Multi Media | abebe         | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia |            | TIN is required           |

    Examples: Format validation
        | name                | merchant_name | email            | phone_number | address                     | tin_number | message                     |
        | Sewasew Multi Media | abebe         | johnexample.com  | 251955555555 | Bole, Addis Ababa, Ethiopia | 0123456789 | invalid email provided      |
        | Sewasew Multi Media | Abebe Kebede  | john@example.com | 1234         | Bole, Addis Ababa, Ethiopia | 1234567890 | invalid phone number        |
        | Sewasew Multi Media | Abebe Kebede  | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | 12345      | TIN must be 10 digits       |
        | Sewasew Multi Media | A             | john@example.com | 251955555555 | Bole, Addis Ababa, Ethiopia | 1234567890 | merchant name is too short  |