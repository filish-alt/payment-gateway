Feature: Create In-App Subscription
  As a user
  I want to create a subscription from the mobile app
  So that I can start using the service

  Background:
    Given a merchant has been registered in the system
    And I have a valid user account
    And I have a valid device fingerprint "test-device-12345"
    And I am authenticated with a valid JWT token

  Scenario: Create in-app subscription successfully
    Given the product has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | frequency_interval | recurring_cycle | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2026-11-25T12:02:02.898098Z | MONTH     | 1                  | 1               | YES                      |
      | Plan 2 | Standard Plan with more features | 20     | 2026-11-25T12:02:02.898098Z | YEAR      | 1                  | 3               | YES                      |
      | Plan 3 | Premium Plan with all features   | 30     | 2026-11-25T12:02:02.898098Z | WEEK      | 1                  | 6               | YES                      |
    When the user sends create in-app subscription request for "Plan 1"
    Then the in-app subscription should be created successfully