Feature: Create User Subscription
As a  User
I want to Subscribe Product Plans
So that I can Get Goods and Services from my Subscription

Feature: User Subscription Management

  # Scenario to create a new user subscription
  Scenario: User should create a new subscription successfully
    Given the product has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | recurring_cycle |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               |
    And the customer selects a subscription plan from the list of plans "Plan 1"
    When the user sends create user subscription request
    Then the subscription should be created successfully