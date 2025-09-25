Feature: Payment Links with Mixed Product Types
    As a merchant
    I want to create payment links with both one-time and recurring products
    So that I can offer flexible payment options to customers

    Background:
        Given a merchant has been registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And there are products with different types:
            | name               | description               | status | product_type | amount |
            | Premium Coffee     | High-quality coffee beans | ACTIVE | ONETIME      | 2500   |
            | Monthly Newsletter | Digital newsletter sub    | ACTIVE | RECURRING    | 0      |
            | Artisan Bread      | Fresh daily bread         | ACTIVE | ONETIME      | 500    |
            | Weekly Meal Plan   | Weekly meal subscription  | ACTIVE | RECURRING    | 0      |
        And the recurring products have prices:
            | product_name       | name                    | description               | amount | frequency | frequency_interval | recurring_cycle | expiration |
            | Monthly Newsletter | Newsletter Basic Plan   | Basic newsletter access   | 1000   | MONTH     | 1                  | 12              | 2025-12-31 |
            | Monthly Newsletter | Newsletter Premium Plan | Premium newsletter access | 2000   | MONTH     | 1                  | 12              | 2025-12-31 |
            | Weekly Meal Plan   | Meal Plan Standard      | Standard weekly meals     | 1500   | WEEK      | 1                  | 52              | 2025-12-31 |
            | Weekly Meal Plan   | Meal Plan Premium       | Premium weekly meals      | 3000   | WEEK      | 1                  | 52              | 2025-12-31 |
        And I am logged in as a merchant user
        And I have the "create-payment-link" And "get-payment-link" permission

    @success @all-recurring
    Scenario: Create payment link with only recurring products
        When I fill out product-based payment link details:
            | title               | product_name       | quantity | customer_can_adjust | min_quantity | max_quantity | total_amount |
            | Subscription Bundle | Monthly Newsletter | 1        | false               | 0            | 0            | 0            |
            | Subscription Bundle | Weekly Meal Plan   | 1        | false               | 0            | 0            | 0            |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        When I send a request to get the payment link by ID
        Then the payment link should be retrieved successfully

    @success @all-onetime
    Scenario: Create payment link with only one-time products
        When I fill out product-based payment link details:
            | title         | product_name   | quantity | customer_can_adjust | min_quantity | max_quantity | total_amount |
            | Coffee Bundle | Premium Coffee | 3        | true                | 1            | 10           | 0            |
            | Coffee Bundle | Artisan Bread  | 5        | true                | 1            | 20           | 0            |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        When I send a request to get the payment link by ID
        Then the payment link should be retrieved successfully

    @success @recurring-multiple-prices
    Scenario: Verify recurring products return multiple price options
        When I fill out product-based payment link details:
            | title           | product_name       | quantity | customer_can_adjust | min_quantity | max_quantity | total_amount |
            | Newsletter Sale | Monthly Newsletter | 1        | true                | 1            | 1            | 0            |
        And I send a request to create the payment link
        Then the payment link should be created successfully
        When I send a request to get the payment link by ID
        Then the payment link should be retrieved successfully
        And the recurring product should have prices with correct details

