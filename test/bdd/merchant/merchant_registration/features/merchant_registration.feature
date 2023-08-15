Feature: Merchant Registration

    As Auser
    I want to register a merchant
    SO That Merchants Can get Access to the system

    @Successful
    Scenario: Successful merchant registration
        Given the user provide the following information:
            | name                | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | abebe         | john@example.com | 123-456-7890 | 123 Main St, City | JD's Shop     | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        When the user sends the merchant registration request
        Then the system should create a merchant with the provided information
        And the registered merchant information should be the same as the given information

    @faild
    Scenario: Merchant Registration Should failed
        Given the user provide the following information:
            | name   | email   | phone_number   | address   | merchant_name   | license_document   | license_number   | tin_number   | secret   | logo   | recurring   | detail   | return_url   | callback_url   |
            | <name> | <email> | <phone_number> | <address> | <merchant_name> | <license_document> | <license_number> | <tin_number> | <secret> | <logo> | <recurring> | <detail> | <return_url> | <callback_url> |
        When the user sends the merchant registration request
        Then the system should display error "<message>"

        Examples:
            | name                | merchant_name | email            | phone_number | address                     | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url     | message                       |
            |                     | abebe         | john@example.com | 0955555555   | Bole, Addis Ababa, Ethiopia | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | name is required | name is required              |
            |                     | abebe         | johnexample.com  | 0955555555   | Bole, Addis Ababa, Ethiopia | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | name is required | invalid email provided        |
            | sewasew multi midia | abebe         |                  | 0955555555   | Bole, Addis Ababa, Ethiopia | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | name is required | email is required             |
            | sewasew multi midia | abebe         | john@example.com |              | Bole, Addis Ababa, Ethiopia | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | name is required | phone_number is required      |
            | sewasew multi midia | abebe         | john@example.com | 0955555      | Bole, Addis Ababa, Ethiopia | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | name is required | invalid phone_number provided |
