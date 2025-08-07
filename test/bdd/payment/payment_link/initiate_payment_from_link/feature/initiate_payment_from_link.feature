Feature: Initiate Payment From Link
    As a customer
    I want to initiate payment from a payment link
    So that I can complete my payment

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a currency exists in the system
            | name | code | status |
            | ETB  | ETB  | ACTIVE |
        And a wallet exists for the merchant
        And a config version exists in the system

    @success
    Scenario: Initiate payment from link with customer details
        Given a payment link exists without pre-bound customer
            | title         | description           | amount | short_code | status |
            | Invoice #123  | Payment for services  | 100.50 | PAY123     | ACTIVE |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment should be initiated successfully
        And a payment intent should be created
        And the payment link should be updated with the payment intent ID

    @success
    Scenario: Initiate payment from link with pre-bound customer
        Given a payment link exists with pre-bound customer
            | title         | description           | amount | short_code | status | customer_phone | customer_name | customer_email    |
            | Invoice #124  | Payment for services  | 200.00 | PAY124     | ACTIVE | +251912345678  | John Doe      | john@example.com  |
        When I initiate payment without providing customer details
        Then the payment should be initiated successfully
        And a payment intent should be created with pre-bound customer details

    @failure
    Scenario: Initiate payment from expired link should fail
        Given an expired payment link exists
            | title         | description           | amount | short_code | status | expires_at           |
            | Invoice #125  | Payment for services  | 150.00 | PAY125     | ACTIVE | 2020-01-01T00:00:00Z |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
        And the error message should contain "expired"

    @failure
    Scenario: Initiate payment from inactive link should fail
        Given a payment link exists with status "INACTIVE"
            | title         | description           | amount | short_code | status   |
            | Invoice #126  | Payment for services  | 75.00  | PAY126     | INACTIVE |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
        And the error message should contain "not active"

    @failure
    Scenario: Initiate payment from already used single-use link should fail
        Given a payment link exists that has already been used
            | title         | description           | amount | short_code | status |
            | Invoice #127  | Payment for services  | 300.00 | PAY127     | ACTIVE |
        When I provide customer details and initiate payment
            | customer_phone | customer_name | customer_email    |
            | +251912345678  | John Doe      | john@example.com  |
        Then the payment initiation should fail
        And the error message should contain "already been used"

    @failure
    Scenario: Initiate payment without required customer details should fail
        Given a payment link exists without pre-bound customer
            | title         | description           | amount | short_code | status |
            | Invoice #128  | Payment for services  | 100.00 | PAY128     | ACTIVE |
        When I initiate payment with incomplete customer details
            | customer_name |
            | John Doe      |
        Then the payment initiation should fail
        And the error message should contain "phone number is required"

