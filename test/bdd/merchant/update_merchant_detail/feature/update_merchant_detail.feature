Feature: Update Merchant Information

    As Auser
    I want to register a merchant
    SO That Merchants Can get Access to the system
    Background:
        Given the user registers with following information:
            | name                | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi midia | abebe         | john@example.com | 251955555555 | 123 Main St, City | JDs Shop      | license.pdf      | LIC12345       | TIN67890   | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "update-merchant-detail" permission

    @Successful
    Scenario: Successful Update Merchant Information
        When the merchant updates the following detail:
            | email           | phone_number | address           | detail |
            | tes@example.com | 251944444444 | 545 Main St, Adig |   test tedt merchant     |
        Then the system should update a merchant Detail with the provided information
        And the Updated merchant information should be the same as the given information
    @faild
    Scenario Outline: Invalid Input Update Merchant Information should failed
        When the merchant updates the following detail:
            | email   | phone_number   | address   |
            | <email> | <phone_number> | <address> |
        Then the system should update a merchant Detail with the provided information
        And the system should display error "<message>"

        Examples:
            | email           | phone_number | address           | message              |
            | tes@example.com | 25294444444  | 545 Main St, Adig | invalid phone number |
            | tes@example.    | 251944444444 | 545 Main St, Adig | invalid email        |
