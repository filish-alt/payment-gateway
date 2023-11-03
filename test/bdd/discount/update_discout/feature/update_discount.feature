Feature: Creating Product Price Configuration
  As A Merchant
  I want to Update a discount
  SO That User Can get Access to my services
  Background:
    Given the merchant has the following subscription plans:
      | name    | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1  | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
      | Plan 2  | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
      | Plan 3  | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    And I am logged in as a merchant user
    And I have the "update-discounts" permission
  @happy
  Scenario: update discounts successfully
   And the merchant has discounts with the following details:
      | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
      | Seifuebs@2f   | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the merchant needs to update discount with the following details:
      | max_redemption | max_budget | max_redemption_per_user | effective_to                | effective_from              | status |
      | 60             | 0          | 2                       | 2022-11-25T12:02:02.898098Z | 2022-11-25T12:02:02.898098Z | ACTIVE |
    When merchant send update discount request
    Then the discount must be updated successfully
   @happy
  Scenario: update discounts successfully
   And the merchant has discounts with the following details:
      | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
      | Seifuebs@2f   | 0              | 20000      | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the merchant needs to update discount with the following details:
      | max_redemption | max_budget | max_redemption_per_user | effective_to                | effective_from              | status |
      | 0             | 300000         | 2                       | 2022-11-25T12:02:02.898098Z | 2022-11-25T12:02:02.898098Z | ACTIVE |
    When merchant send update discount request
    Then the discount must be updated successfully
  
  # @failure
  #  Scenario: update discounts with invalid input
  #   And the merchant needs to update discount with the following details:
  #      | max_redemption   | max_budget   | max_redemption_per_user   | effective_to   | effective_from   | status   | 
  #      | <max_redemption> | <max_budget> | <max_redemption_per_user> | <effective_to> | <effective_from> | <status> |
  #   When merchant send update discount request
  #   Then the discount must be updated successfully
  # Examples:
  #     | max_redemption | max_budget | max_redemption_per_user | effective_to                | effective_from              | status |
  