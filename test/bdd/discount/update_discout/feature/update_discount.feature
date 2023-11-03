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
      | max_redemption   | max_budget   | max_redemption_per_user   | effective_to   | effective_from   | status   |
      | <max_redemption> | <max_budget> | <max_redemption_per_user> | <effective_to> | <effective_from> | <status> |
    When merchant send update discount request
    Then the discount must be updated successfully
   Examples:
      | max_redemption | max_budget | max_redemption_per_user | effective_from              | effective_to                | status |
      | 60             | 0          | 2                       | 2022-11-25T12:02:02.898098Z | 2022-11-25T12:02:02.898098Z | ACTIVE |
      | 0              | 0          | 2                       | 2022-11-25T12:02:02.898098Z | 2022-11-25T12:02:02.898098Z | ACTIVE |
      | 0              | 0          | 0                       | 0001-01-01T00:00:00Z        | 2022-11-25T12:02:02.898098Z | ACTIVE |
      | 0              | 0          | 0                       | 0001-01-01T00:00:00Z        | 0001-01-01T00:00:00Z        | ACTIVE |
   @happy
  Scenario: update discounts successfully
   And the merchant has discounts with the following details:
      | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency |
      | Seifuebs@2f   | 0              | 20000      | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the merchant needs to update discount with the following details:
      | max_redemption | max_budget | max_redemption_per_user | effective_to                | effective_from              | status |
      | 0              | 300000     | 2                       | 2022-11-25T12:02:02.898098Z | 2022-11-25T12:02:02.898098Z | ACTIVE |
    When merchant send update discount request
    Then the discount must be updated successfully
  
  @failure
   Scenario: update discounts with invalid input
      And the merchant has discounts with the following details:
        | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_from       | effective_to         | duration  | number_of_cycles | amount | discount_type | currency |
        | Seifuebs@2f   | 60             | 0          | 2                       | 2022-08-12T23:00:00Z | 2022-09-15T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the merchant needs to update discount with the following details:
       | max_redemption   | max_budget   | max_redemption_per_user   | effective_to   | effective_from   | status   |
       | <max_redemption> | <max_budget> | <max_redemption_per_user> | <effective_to> | <effective_from> | <status> |
    When merchant send update discount request
    Then the discount failed to update with error message "<message>"
  Examples:
      | max_redemption | max_budget | max_redemption_per_user | effective_from              | effective_to                | status | message                                                             |
      | 70             | 0          | 3                       | 2022-08-11T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | effective_from could not be earlier than before                     |
      | 70             | 0          | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-10T12:02:02.898098Z | ACTIVE | effective_to could not be earlier than before                       |
      | 50             | 0          | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | max_redemption could not be lessthan than before                    |
      | 70             | 0          | 1                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | max_redemption_per_user could not be lessthan than before           |
      | 70             | 0          | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | hksbv  | status could be among ACTIVE,PENDING and INACTIVE                   |
      | 70             | 7          | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | Unable to Update max_budget the discount is set with Max_redemption |
 Scenario: update discounts with invalid input
      And the merchant has discounts with the following details:
        | discount_code | max_redemption | max_budget | max_redemption_per_user | effective_from       | effective_to         | duration  | number_of_cycles | amount | discount_type | currency |
        | Seifuebs@2f   | 0             | 20000         | 2                       | 2022-08-12T23:00:00Z | 2022-09-15T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      |
    And the merchant needs to update discount with the following details:
       | max_redemption   | max_budget   | max_redemption_per_user   | effective_to   | effective_from   | status   |
       | <max_redemption> | <max_budget> | <max_redemption_per_user> | <effective_to> | <effective_from> | <status> |
    When merchant send update discount request
    Then the discount failed to update with error message "<message>"
  Examples:
      | max_redemption | max_budget | max_redemption_per_user | effective_from              | effective_to                | status | message                                                             |
      | 0              | 10000      | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | max_budget could not be lessthan before                             |
      | 2              | 0          | 3                       | 2022-08-13T12:02:02.898098Z | 2022-09-27T12:02:02.898098Z | ACTIVE | Unable to Update Max_redemption the discount is set with Max_budget |
      
  