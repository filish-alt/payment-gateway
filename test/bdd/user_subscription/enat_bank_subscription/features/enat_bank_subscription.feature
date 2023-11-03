Feature: Checkout Subscription with Enat Bank
As a  User
I want to Checkout my subscription with enat bank
So that I can pay for subscription from my enatbank account

Feature: User Subscription with enat bank
  Background:
   Given the product has the following subscription plans:
      | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                       |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                       |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                       |
  Scenario: User should  checkout subscriotion with enatbank successfully
    And the user already subscribe for "Plan 1"
    When the user sends checkout subscription request with enatbank
    Then the system should return topay url for the user
  Scenario: User should  checkout subscriotion with discount by enatbank successfully
    And the merchant has discounts with the following details:
      | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
      | Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the user already subscribe for "Plan 1"
    When the user sends checkout subscription request with enatbank including discountCode
    Then the system should return topay url for the user