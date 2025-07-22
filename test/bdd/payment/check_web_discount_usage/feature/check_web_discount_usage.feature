Feature: Check Web Discount Usage
    As a merchant,
    I want to verify the web discount usage for users,
    So that users can apply valid discounts when making a one-time payment.

    Background:
        Given a merchant is registered in the system with the following details:
            | name               | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
            | sewasew multimedia | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 1234567890 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
        And the merchant has discounts with the following details:
            | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | amount | effective_from       | effective_to         | duration | discount_type | currency | payment_type |
            | 1Seifuebs@2f  | false        | 0              | 1000       | 1                       | 50     | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | ONETIME      |
            | 2Seifuebs@2f  | false        | 3              | 0          | 2                       | 30     | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | PERCENT       | ETB      | ONETIME      |
            | 3Seifuebs@2f  | false        | 0              | 199        | 10                      | 50     | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | ONETIME      |
            | 4Seifuebs@2f  | false        | 0              | 119        | 10                      | 60     | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | PERCENT       | ETB      | ONETIME      |
            |               | true         | 3              | 0          | 10                      | 50     | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | ONETIME      |
        And there are the following registered customers:
            | full_name     | phone_number | email                     | status |
            | abebe tasew   | 251944556677 | testCustomer1@example.com | ACTIVE |
            | kebede chala  | 251944556688 | testCustomer2@example.com | ACTIVE |
            | girum denekew | 251944556699 | testCustomer3@example.com | ACTIVE |
            | biruk belhu   | 251944556650 | testCustomer4@example.com | ACTIVE |

    @Successful
    Scenario: Successfully applying web discount when all conditions are met
        When the customer "kebede chala" creates a payment intent using the discount code "2Seifuebs@2f"
        Then the discount should be successfully applied to the payment intent

    @Successful
    Scenario: Successfully applying automatic web discount when all conditions are met
        When the customer "kebede chala" creates a payment intent using automatic discount
        Then the discount should be successfully applied to the payment intent  

    @Failed
    Scenario: Discount application fails when max redemptions per user are exceeded
        And the customer "abebe tasew" has already used the discount code "1Seifuebs@2f"
        When the customer attempts to create a payment intent using the same discount code
        Then the discount cannot be applied to the payment intent

    @Failed
    Scenario: Discount application fails when total redemptions are exceeded
        And 3 customers have successfully created payment intents using the discount code "2Seifuebs@2f"
        When the customer "biruk belhu" tries to create a payment intent using the same discount code
        Then the discount cannot be applied to the payment intent

    @Failed
    Scenario: Automatic Discount application fails when total redemptions are exceeded
        And 3 customers have successfully created payment intents using automatic discount
        When the customer "biruk belhu" tries to create a payment intent using the same discount code
        Then the discount cannot be applied to the payment intent 

    @Failed
    Scenario: Flat discount application fails when the max budget is exceeded
        And 3 customers have successfully created payment intents using the discount code "3Seifuebs@2f"
        When the customer "biruk belhu" tries to create a payment intent using the same discount code
        Then the discount cannot be applied to the payment intent

    @Failed
    Scenario: Percent discount application fails when the max budget is exceeded
        And the customer "abebe tasew" has already used the discount code "4Seifuebs@2f"
        When the customer "girum denekew" tries to create a payment intent using the same discount code
        Then the discount cannot be applied to the payment intent
