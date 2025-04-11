Feature: Create Provider configuration
    As a merchant
    I want to add private paymentProvider configuration
    So that a merchant can deal with any paymentProvider
    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are multiple bank options available
            | bank      |
            | CBE       |
            | TELEBIRR  |
            | Enat Bank |
        And I am logged in as a merchant user
        And I have the "create-payment-provider-config" permission
    Scenario:Successfully added a new bank account
        When I send a request to add private Telebirr configuration
        Then the request should be Successful