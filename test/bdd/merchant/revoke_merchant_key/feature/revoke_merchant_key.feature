Feature: Revoke Merchant key
    As a user
    I want to register a merchant
    So that merchants can get access to the system

    Background:
        Given the merchant registers with the following information:
            | name                | status | merchant_name | email            | phone_number | address           | merchant_name | license_document | license_number | tin_number | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | Abebe         | john@example.com | 251955555555 | 123 Main St, City | JDs Shop      | license.pdf      | LIC12345       | 0123456789 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "revoke-merchant-key" permission

    @Successful
    Scenario: Successful revocation of merchant key
        Given a merchant key exists
        When I send a request to revoke the API key
        Then the system should revoke the API key
