Feature: Initialize new biller payment
    As a merchant
            I want to add biller payment
                So that my users can pay their bills from their wallet and mobile bank.

    Background:
        Given a merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456789 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And I have the "generate-merchant-payment-key" permission

    Scenario: Generate merchant payment key successfully
        When I request to generate a merchant payment client id and client secret
        Then I should receive the client secret and client id for the given payment method
    Scenario: ReGenerate merchant payment key successfully
            And I generate a merchant payment client id and client secret
        When I request to regenerate a merchant payment client id and client secret
        Then I should receive the client secret and client id for the given payment method