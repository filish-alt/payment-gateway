Feature: Subscription Payment with Telebirr
    Background:
        Given a company has the following subscription plans:
            | name   | description                      | amount | expiration                  | frequency | recurring_cycle |
            | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               |
            | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               |
            | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               |
        And a user subscribes with third-party_id of "f7fc6831-1902-4979-a578-f0aa931456e4"            
    Scenario: cancel user_subscription
        When user needs to cancel his subscription
        Then the System should send cancel request to Telebirror server
        And the user subscription and subscription method status should be status canceled