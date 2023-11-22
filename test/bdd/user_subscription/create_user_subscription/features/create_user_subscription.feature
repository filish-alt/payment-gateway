Feature: Create User Subscription
As a  User
I want to Subscribe Product Plans
So that I can Get Goods and Services from my Subscription

Feature: User Subscription Management

  # Scenario to create a new user subscription
  Scenario: User should create a new subscription successfully
    Given the product has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | frequency_interval | recurring_cycle | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1                  | 1               | YES                      |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 1                  | 3               | YES                      |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 1                  | 6               | YES                      |
    And the customer selects a subscription plan from the list of plans "Plan 1"
    When the user sends create user subscription request
    Then the subscription should be created successfully