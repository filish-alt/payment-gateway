Feature: Cancel user Subscription
 As Merchant
    I want to provide ability to cancel Subscription plan
    SO That Users Can Cancel their Subscription Plan
    Scenario: cancel user_subscription with Status cancelling
        Given a company has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                       |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                       |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                       |
        And While customers subscribe for the firstplan the merchant needs to delete the first plan        
        When cron starts to cancel subscription with status cancelling
        Then subscriptions under the first plan could be cancelled successfully