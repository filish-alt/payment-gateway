Feature: Create Payment Link
    As a merchant
    I want to create payment links
    So that I can share them with customers for payments

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "create-payment-link" permission

    @success
    Scenario: Successfully create a payment link
        When I fill out the following payment link details
            | title         | description           | amount | customer_phone | customer_name | customer_email    | expires_at              | is_product_based|   status |
            | Invoice #123  | Payment for services  | 100.50 | +251912345678  | John Doe      | john@example.com  | 2025-08-28T23:59:59Z   |   NO             | ACTIVE |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        And the response should contain the payment link details

    @success
    Scenario: Create payment link with minimal required fields
        When I fill out the following payment link details
            | title        | amount | expires_at             | is_product_based | status |
            | Simple Link  | 50.00  | 2025-08-28T23:59:59Z   | NO              |  ACTIVE  |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        And the response should contain the payment link details
    @success
    Scenario: Create payment link successfully
      Given there are a list of registered products:
        | name                 | description  | status     | payment_type    |
        | Sewasew Music Stream | test product | ACTIVE     | RECURRING       |
        | Ride Food            | test2 product| ACTIVE     | RECURRING       |    
      When I fill out the following payment link details
        | title            | expires_at           | product_name            | quantity | customer_can_adjust | min_quantity | max_quantity |amount|is_product_based| status   |
        | Simple Link      | 2025-08-30T23:59:59Z | Sewasew Music Stream    | 1        | true                | 1            | 3            |0     | YES           | ACTIVE    |
        | Simple Link      | 2025-08-30T23:59:59Z | Ride Food               | 2        | true                | 2            | 2            |0     | YES            |  ACTIVE  |
      Then the payment link should be created successfully
      And the response should contain the payment link details
    

