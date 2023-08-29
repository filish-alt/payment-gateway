# Scenario to create a new user subscription
Feature: Create User Subscription
As a  system administrator
I want to process recurring payments
So that I can minimize merchant side hassle and get new merchants
    Background:
         Given the product has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | NO                       |
    Scenario: System should process recurring payments
        And 3 subscribers subscribe from the above given plans at different time with successful first payment
        When the time to pay next time reaches
        Then there must be payment Intent for those subscriptions
    # Scenario: System should cancelled subscriptions canclled by users
    #     And 5 subscribers subscribe from the above given plans at different time with successful first payment
    #     And user Cancels subscription with plan 3
    #     When the time to pay next time reaches
    #     Then the user subscription status should be "Cancelled"
    # Scenario: System should update subscriptions their grace_period is ended to  status PassDue  
    #     And 5 subscribers subscribe from the above given plans at different time with successful first payment
    #     When the time to pay next time reaches
    #     Then the user subscription status should be "PASSDUE"