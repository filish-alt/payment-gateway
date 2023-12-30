Feature: Subscription Payment with Telebirr
  As Auser
  I want to subscripe to the given subscription plan
  SO That I Can get Access to the service
  Background:
    Given a company has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
  Scenario: Confirm first payment with Telebirr
    When user chooses to pay with Telebirr and completes creating the mandate and first payment is initiated
    And Init transaction callBacknotification is sent successfully
    Then the UserSubscription status should be Active
    And the paymentIntent status should be succeeded