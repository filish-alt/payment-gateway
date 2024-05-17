Feature: Subscription Payment with Airtime
  As Auser
  I want to subscripe to the given subscription plan
  SO That I Can get Access to the service
  Background:
    Given a company has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
  # Scenario: Confirm Subscription with Airtime
  #   When MA sents subscription dataSync
  #   Then the user subscription status could be 'ACTIVE'
  #   And paymentIntent status should be 'succeeded'
  Scenario: Confirm Recurring First Time Subscription with Airtime
    And MA sents subscription dataSync and the user subscription failed
    When cron initiate Airtime first time subscription with status pending
    Then paymentIntent status should be 'succeeded'