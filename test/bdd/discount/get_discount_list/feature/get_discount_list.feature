Feature: Get Lists of Subscriptions
    As Merchant Administrator
    I want to Get list of Discounts
    SO That My I Can manage discount budget and view discount history
    Background:
        Given the merchant has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
        And the merchant has discounts with the following details:
            | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
            | 1Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE      | 0                | 2      | FLAT          | ETB      |
            | 2Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | PERCENT       | ETB      |
            | 3Seifuebs@2f   | 0              | 20000      | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
            | 4Seifuebs@2f   | 50             | 0          | 4                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
            | 5Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | FOREVER   | 0                | 2      | FLAT          | ETB      |
            | 6Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
        And A registered permission
            | name        | description | effect | action | resource                         | fields |
            | create role | create role | allow  | create | payment-gateway:roles:createrole | *      |
            | delete role | delete role | allow  | delete | payment-gateway:roles:deleterole | *      |
        And A role with the above permission
            | name      |
            | moderator |
        And I am logged in as a merchant user
        And I have the "list-discounts" permission
    @happy
    Scenario: Merchant Gets lists of Discounts by discount_Code Successfully
            When merchant needs to get the discount list
            Then the system should respond all discounts of the merchant
    @happy
    Scenario: Merchant Gets lists of Discount_codes Successfully
            When merchant needs to get the discount_codes list
            Then the system should respond all discount_codes of the merchant