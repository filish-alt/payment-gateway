Feature: List Payment Links
    As a merchant
    I want to list my payment links
    So that I can manage them

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a currency exists in the system
            | name | code | status |
            | ETB  | ETB  | ACTIVE |
        And a wallet exists for the merchant
        And I am logged in as a merchant user
        And I have the "list-payment-links" permission

    @success
    Scenario: Get list of payment links
        Given multiple payment links exist in the system
            | title         | description           | amount | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
            | Invoice #124  | Payment for goods     | 250.00 | PAY124     | ACTIVE |
            | Invoice #125  | Payment for support   | 75.25  | PAY125     | INACTIVE |
        When I send a request to list payment links
        Then the payment links should be listed successfully
        And the response should contain 3 payment links
        And the response should contain pagination metadata

    @success
    Scenario: Get empty list when no payment links exist
        When I send a request to list payment links
        Then the payment links should be listed successfully
        And the response should contain 0 payment links

    @success
    Scenario: Filter payment links by status
        Given multiple payment links exist in the system
            | title         | description           | amount | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
            | Invoice #124  | Payment for goods     | 250.00 | PAY124     | ACTIVE |
            | Invoice #125  | Payment for support   | 75.25  | PAY125     | INACTIVE |
        When I send a request to list payment links with status filter "ACTIVE"
        Then the payment links should be listed successfully
        And the response should contain 2 payment links
        And all returned payment links should have status "ACTIVE"

    @success
    Scenario: Paginate payment links
        Given multiple payment links exist in the system
            | title         | description           | amount | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
            | Invoice #124  | Payment for goods     | 250.00 | PAY124     | ACTIVE |
            | Invoice #125  | Payment for support   | 75.25  | PAY125     | ACTIVE |
            | Invoice #126  | Payment for training  | 150.00 | PAY126     | ACTIVE |
            | Invoice #127  | Payment for hosting   | 300.00 | PAY127     | ACTIVE |
        When I send a request to list payment links with page 1 and per_page 2
        Then the payment links should be listed successfully
        And the response should contain 2 payment links
        And the pagination metadata should show page 1 of multiple pages

