Feature: Initializa new payment
    As a payment method
            I want to ask token
                So that to send biller request to pg

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And Generate merchant payment key successfully

    Scenario: Generate biller token
        When I request to generate biller token
        Then I should see biller token details
    Scenario: send Query request
        When I request to generate biller token
            And I send Query request
        Then I should see success Query response
    Scenario: send Payment request
        When I request to generate biller token
            And I send Query request
            And I send Payment request
        Then I should see success Payment response