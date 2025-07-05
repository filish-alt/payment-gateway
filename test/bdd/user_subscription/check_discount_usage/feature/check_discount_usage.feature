Feature: Check Discount Usage
    As a merchant,
    I want to verify the discount usage for users,
    So that users can apply valid discounts when subscribing to a plan.

    Background:
        Given the merchant has the following subscription plans:
            | name   | description                       | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Essential Plan with less features | 10     | 2028-11-25T12:02:02.898098Z | DAY       | 8               | YES                      |
            | Plan 2 | Basic Plan with limited features  | 20     | 2028-11-25T12:02:02.898098Z | WEEK      | 7               | YES                      |
            | Plan 3 | Standard Plan with more features  | 30     | 2028-11-25T12:02:02.898098Z | MONTH     | 6               | YES                      |
            | Plan 4 | Premium Plan with all features    | 40     | 2028-11-25T12:02:02.898098Z | YEAR      | 5               | YES                      |
        And the merchant has discounts with the following details:
            | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration | discount_type | currency | payment_type |
            | 1Seifuebs@2f  | false        | 0              | 1000       | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | RECURRING    |
            | 2Seifuebs@2f  | false        | 3              | 0          | 2                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | PERCENT       | ETB      | RECURRING    |
            | 3Seifuebs@2f  | false        | 0              | 49         | 10                      | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | RECURRING    |
            | 4Seifuebs@2f  | false        | 0              | 9          | 10                      | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | PERCENT       | ETB      | RECURRING    |
            |               | true         | 3              | 0          | 10                      | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE     | FLAT          | ETB      | RECURRING    |
        And there are a list of registered customers:
            | full_name     | phone_number | email                     | status |
            | abebe tasew   | 251944556677 | testCustomer1@example.com | ACTIVE |
            | kebede chala  | 251944556688 | testCustomer2@example.com | ACTIVE |
            | girum denekew | 251944556699 | testCustomer3@example.com | ACTIVE |
            | biruk belhu   | 251944556650 | testCustomer4@example.com | ACTIVE |

    @Successful
    Scenario: Successfully applying discount when all conditions are met
        When the customer "kebede chala" subscribes to "Plan 3" using discount code "2Seifuebs@2f"
        Then the discount should be successfully applied to the subscription

    @Successful
    Scenario: Successfully applying automatic discount when all conditions are met
        When the customer "kebede chala" subscribes to "Plan 3" using automatic discount
        Then the discount should be successfully applied to the subscription

    @Failed
    Scenario: Discount application fails when max redemptions per user are exceeded
        And the customer "abebe tasew" has already used discount code "1Seifuebs@2f" for "Plan 1"
        When the customer attempts to subscribe to "Plan 2" using the same discount code
        Then the discount cannot apply on the subscription

    @Failed
    Scenario: Discount application fails when total redemptions are exceeded
        And 3 subscribers subscribe from the above given plans with discount code "2Seifuebs@2f"
        When the customer "biruk belhu" tries to subscribe to "Plan 4" using the same discount code
        Then the discount cannot apply on the subscription

    @Failed
    Scenario: Automatic Discount application fails when total redemptions are exceeded
        And 3 subscribers subscribe from the above given plans with automatic discount
        When the customer "biruk belhu" tries to subscribe to "Plan 4" using the same discount code
        Then the discount cannot apply on the subscription    

    @Failed
    Scenario: Flat Discount application fails when the max budget is exceeded
        And 3 subscribers subscribe from the above given plans with discount code "3Seifuebs@2f"
        When the customer "biruk belhu" tries to subscribe to "Plan 4" using the same discount code
        Then the discount cannot apply on the subscription

    @Failed
    Scenario: Percent Discount application fails when the max budget is exceeded
        And the customer "abebe tasew" has already used discount code "4Seifuebs@2f" for "Plan 2"
        When the customer "girum denekew" tries to subscribe to "Plan 4" using the same discount code
        Then the discount cannot apply on the subscription
