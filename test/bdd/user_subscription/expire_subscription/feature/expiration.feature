# Scenario to create a new user subscription
Feature: Create User Subscription
As a  system administrator
I want to expire timed out sucbscriptions 
So that I can minimize merchant side hassle and get new merchants
    Background:
         Given the product has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | NO                       |
    Scenario: System should expire timed out subscriptions
        And a customer have subscriptions on process
        When the time to process is timed out the subscription could expire
        Then subscription status should be "EXPIRED"
    Scenario: System should reject createing subscription if it has already subscription in process  
        And a customer have subscriptions on process
        When the customer trys to create a new subscription
        Then there must be error with message "you have a subscription in progress"