Feature: List Payment Links
    As a merchant
    I want to list my payment links
    So that I can manage them

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "list-payment-links" permission

    @success
    Scenario: Get list of payment links
        Given multiple payment links exist in the system
            | title         | description             | total_amount |   code     | status | link_url  |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE | https://example.com/link1  |
            | Invoice #124  | Payment for goods     | 250.00 | PAY124     | ACTIVE | https://example.com/link2   |
            | Invoice #125  | Payment for support   | 75.25  | PAY125     | INACTIVE | https://example.com/link3 |
        When I send a request to list payment links
        Then the payment links should be listed successfully
    
    @success
    Scenario: Filter payment links by status
        Given multiple payment links exist in the system
            | title         | description           | total_amount |   code       | status |   link_url    |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE | https://example.com/link1  | 
            | Invoice #124  | Payment for goods     | 250.00 | PAY124     | ACTIVE  | https://example.com/link1  | 
            | Invoice #125  | Payment for support   | 75.25  | PAY125     | INACTIVE | https://example.com/link1  |
        When I send a request to list payment links with status filter "ACTIVE"
        Then the payment links should be listed successfully
        


