Feature: Create Payment Link
    As a merchant
    I want to create payment links
    So that I can share them with customers for payments

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And a currency exists in the system
            | name | code | status |
            | ETB  | ETB  | ACTIVE |
        And a wallet exists for the merchant
        And I am logged in as a merchant user
        And I have the "create-payment-link" permission

    @success
    Scenario: Successfully create a payment link
        When I fill out the following payment link details
            | title         | description           | amount | customer_phone | customer_name | customer_email    | expires_at              |
            | Invoice #123  | Payment for services  | 100.50 | +251912345678  | John Doe      | john@example.com  | 2024-12-31T23:59:59Z   |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        And the response should contain the payment link details

    @success
    Scenario: Create payment link with minimal required fields
        When I fill out the following payment link details
            | title        | amount |
            | Simple Link  | 50.00  |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        And the response should contain the payment link details

    @failure
    Scenario Outline: Create payment link with invalid data should fail
        When I fill out the following payment link details
            | title   | amount   | customer_phone   | customer_email   | expires_at   |
            | <title> | <amount> | <customer_phone> | <customer_email> | <expires_at> |
        And I send a request to create the payment link
        Then the payment link creation should fail
        And the error message should be "<message>"

        Examples:
            | title | amount | customer_phone | customer_email | expires_at            | message                                  |
            |       | 100    | +251912345678  | john@test.com  | 2024-12-31T23:59:59Z | title is required                        |
            | Test  | 0      | +251912345678  | john@test.com  | 2024-12-31T23:59:59Z | amount must be greater than or equal to 1|
            | Test  | -10    | +251912345678  | john@test.com  | 2024-12-31T23:59:59Z | amount must be greater than or equal to 1|
            | Test  | 100    | 123456         | john@test.com  | 2024-12-31T23:59:59Z | invalid phone number                     |
            | Test  | 100    | +251912345678  | invalid-email  | 2024-12-31T23:59:59Z | invalid email provided                   |
            | Test  | 100    | +251912345678  | john@test.com  | 2020-01-01T00:00:00Z | expires_at must be in the future        |

