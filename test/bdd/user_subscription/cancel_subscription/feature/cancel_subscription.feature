Feature: Subscription Payment with Telebirr
 As Merchant
    I want to provide ability to cancel Subscription plan
    SO That Users Can Cancel their Subscription Plan
    Background:
        Given a company has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                       |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                       |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                       |    
    Scenario: cancel user_subscription
        And a user subscribes with third-party_id of "f7fc6831-1902-4979-a578-f0aa931456e4" 
        When user needs to cancel his subscription
        Then the System should send cancel request to paymentProvider server
        And the user subscription and subscription method status should be status canceled
    Scenario: cancel user_subscription with user domain
        And I am logged in as a customer user
        And a user subscribes with third-party_id of "f7fc6831-1902-4979-a578-f0aa931456e4" 
        When user needs to cancel his subscription with user domain
        Then the System should send cancel request to paymentProvider server
        And the user subscription and subscription method status should be status canceled
    Scenario: confirm cancel subscription with Telebirr
        And a user sends cancel request to his subscription successfully
        When cancel Sabscription callBacknotification is sent with "<statuscode>"
        Then the UserSubscription and subscriptionPaymentMethod status should be canceled and mandate status would be "<mandateStatus>"
    Examples:
    | statuscode | mandateStatus |
    | 0          | CANCELED      |
    | 12         | ACTIVE        |