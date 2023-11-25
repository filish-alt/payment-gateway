# Scenario to create a new user subscription
Feature: Create User Subscription
As a  system administrator
I want to process handle cancelled Subscriptions
So that I can minimize merchant side hassle and get new merchants
    Background:
         Given the product has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | NO                       |
    Scenario: System should cancelled subscriptions canclled by users
        And 3 subscribers subscribe from the above given plans at different time with successful first payment
        And first user Cancels subscription and the subscription ignore immediate cancellation
        When the time to pay next time reaches
        Then the first user subscription could not have payment intent with processing status