Feature: Update Merchant Information

    As a user
    I want to register a merchant
    So that merchants can get access to the system

    Background:
        Given the merchant registers with the following information:
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | Abebe         | john@example.com | 251955555555 | 123 Main St, City | JDs Shop      | license.pdf      | LIC12345       | 0123456789 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "update-merchant-detail" permission

    @Successful
    Scenario: Successful Update Merchant Information
        When the user wants to update the merchant details with the following data:
            | email           | phone_number | address            | detail             |
            | tes@example.com | 251944444444 | 545 Main St, Addis | test text merchant |
        Then the user requests to update the merchant details
        And the updated merchant information should be the same as the given information

    @failed
    Scenario Outline: Invalid Input Update Merchant Information should fail
        When the user wants to update the merchant details with the following data:
            | email   | phone_number   | address   |
            | <email> | <phone_number> | <address> |
        Then the user requests to update the merchant details
        And the system should display error "<message>" if the input is invalid

        Examples:
            | email           | phone_number | address                  | message              |
            | tes@example.com | 25294444444  | 545 Main St, Addis Ababa | invalid phone number |
            | tes@example.    | 251944444444 | 545 Main St, Addis Ababa | invalid email        |
