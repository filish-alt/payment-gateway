Feature: Get Lists of Subscriptions
    As Merchant Administrator
    I want to Get list of Prices
    SO That My Customers Can get Access to the subscription plans 
    Background:
        Given a company have the following subscriptions:
        | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
        | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
        | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
        | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    Scenario: Merchant Gets lists of subscriptions plans or prices
        When merchant needs to get the price list
        Then the system should respond all price lists
