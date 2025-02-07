Feature: Check if Discount code is available
    As A Merchant
            I want to register a discount
                SO That User Can get Access to my services
    Background:
        Given the merchant has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
            And the merchant needs to create discount with the following details:
                | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | discount_type | currency | payment_type |
                | Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | FLAT          | ETB      | RECURRING    |
            And I am logged in as a merchant user
            And I have the "check-discount-code-exists" permission
    @happy
    Scenario: Checking Existing DiscountCode
        When the merchant sends a request to check if discount code exists
        Then the system should return true.