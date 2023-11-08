Feature: Validate Discount Code
  As a Merchant,
  I want to get discount by its id,
  So that can be informed of the discount details.

  Background:
    Given the merchant has the following subscription plans:
      | name    | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1  | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
      | Plan 2  | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
      | Plan 3  | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    And the merchant has discounts with the following details:
      | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
      | Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And I am logged in as a merchant user
    And I have the "get-discount-detail" permission

    @happy
    Scenario: the merchant gets discount information with the given id
    When the merchant sends get discount request
    Then the merchant should get the discount information

    @fail
    Scenario: the merchant requests a discount information with unknown id
    When the merchant requests a discount information with unknown id
    Then the system should respond status Not Found