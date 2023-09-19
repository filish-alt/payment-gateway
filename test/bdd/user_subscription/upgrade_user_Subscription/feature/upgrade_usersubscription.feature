Feature: Upgrade Subscription
 As Merchant
    I want to provide ability to Upgrade Subscription plan
    SO That Users Can Cancel their Subscription Plan
    Background:
        Given a company has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    Scenario: cancel user_subscription
        And a user subscribes for first plan
        When user needs to upgrade to third plan
        Then the System should cancel the user-subscription for first plan
        And the user_subscription for third plan should be ACTIVE