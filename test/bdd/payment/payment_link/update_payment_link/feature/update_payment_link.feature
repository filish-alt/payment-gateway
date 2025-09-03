Feature: Update Payment Link
    As a merchant
    I want to update payment links
    So that I can modify their details as needed

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a payment link exists in the system
            | title         | description           | total_amount    | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
        And I am logged in as a merchant user
        And I have the "update-payment-link" permission

    @success
    Scenario: Successfully update payment link title and description
        When I update the payment link with the following details
            | title                 | description               |  status  |
            | Updated Invoice #123| Updated payment description |  ACTIVE |
        Then the payment link should be updated successfully
       


    @success
    Scenario: Update multiple fields at once
        When I update the payment link with the following details
            | title              | description               | status   | expires_at              |
            | Multi Update Test  | Updated description       | INACTIVE | 2055-06-30T23:59:59Z    |
        Then the payment link should be updated successfully
        



