Feature: Create Payment Link
    As a merchant
    I want to create payment links
    So that I can share them with customers for payments

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And I am logged in as a merchant user
        And I have the "create-payment-link" permission

    @success
    Scenario: Successfully create a payment link
        When I fill out the following payment link details
            | title   | description          | total_amount | customer_phone | customer_name | customer_email   |
            | Invoice | Payment for services | 100.50       | +251912345678  | John Doe      | john@example.com |
        And I send a request to create the payment link
        Then the payment link should be created successfully

    @success
    Scenario: Create payment link with minimal required fields
        When I fill out the following payment link details
            | title       | total_amount |
            | Simple Link | 50.00        |
        And I send a request to create the payment link
        Then the payment link should be created successfully
    @success
    Scenario: Create payment link successfully
        Given there are a list of registered products:
            | name                 | description   | status | product_type | amount |
            | Sewasew Music Stream | test product  | ACTIVE | ONETIME      | 5000   |
            | Ride Food            | test2 product | ACTIVE | ONETIME      | 5000   |
        When I fill out product-based payment link details
            | title       | product_name         | quantity | customer_can_adjust | min_quantity | max_quantity | total_amount |
            | Simple Link | Sewasew Music Stream | 1        | true                | 1            | 3            | 0            |
            | Simple Link | Ride Food            | 2        | true                | 2            | 2            | 0            |
        And I send a request to create the payment link
        Then the payment link should be created successfully

    @custom-amount @success
    Scenario: Successfully create a dynamic amount payment link
        When I fill out the following payment link details
            | title   | description          | total_amount | customer_phone | customer_name | customer_email   |
            | Invoice | Payment for services | 0            | +251912345678  | John Doe      | john@example.com |
        And I send a request to create the payment link
        Then the payment link creation should succeed and allow custom amounts

    @custom-amount @failure
    Scenario: Fail to create payment link with negative amount
        When I fill out the following payment link details
            | title   | description          | total_amount | customer_phone | customer_name | customer_email   |
            | Invoice | Payment for services | -50.0        | +251912345678  | John Doe      | john@example.com |
        And I send a request to create the payment link
        Then the payment link creation should fail with error "amount can not be less than zero"

