Feature: Validate Discount Code
  As a System Administrator,
  I want to validate the provided discount code before applying it,
  So that the user can be informed of the discount details.

  Background:
    Given the merchant has the following subscription plans:
      | name    | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancel_require |
      | Plan 1  | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                      |
      | Plan 2  | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                      |
      | Plan 3  | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                      |
    And the merchant has discounts with the following details:
      | discount_code | is_automatic | max_redemption | max_budget | max_redemption_per_user | effective_to         | effective_from       | duration  | number_of_cycles | amount | discount_type | currency | payment_type |
      | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      | RECURRING    |
      | Seifuebs@2f   | false        | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | REPEATING | 2                | 2      | FLAT          | ETB      | ONETIME      |
      |               | true         | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE      | 0                | 2      | FLAT          | ETB      | RECURRING    |
      |               | true         | 50             | 0          | 1                       | 2009-11-10T23:00:00Z | 2009-11-12T23:00:00Z | ONCE      | 0                | 2      | FLAT          | ETB      | ONETIME      |

  @happy
  Scenario: Validating a Successful Discount Code
    When the merchant sends a request to validate an active discount code
    Then the system should return payment details after applying the discount.
  @happy
  Scenario: Validating a Successful Discount Code for ONETIME
    When the merchant sends a request to validate an active discount code for ONETIME
    Then the system should return payment details after applying the discount.
  @happy
  Scenario: Validating a Successful Automatic Discount Code for RECURRING
    When the merchant sends a request to validate an active automatic discount code for RECURRING
    Then the system should return discount application details after applying the discount.
  @happy
  Scenario: Validating a Successful Automatic Discount Code for ONETIME
    When the merchant sends a request to validate an active automatic discount code for ONETIME
    Then the system should return discount application details after applying the discount.  
  @fail
  Scenario: Validating Discount Code with invalid input
    When the merchant sends a request to validate an active discount code with the following details:
    | discount_code   | id   | payment_type   |
    | <discount_code> | <id> | <payment_type> |
    Then Then the system should return an error message saying "<message>"
    Examples:
      | discount_code | id                                   | payment_type | message                   |
      |               | 9c28f4ff-5798-43db-ba4a-f24a29919b4a | RECURRING    | discount code is required |
      | Seifuebs@2f   | 00000000-0000-0000-0000-000000000000 | RECURRING    | id is required            |
      | Seifuebs@2f   | 9c28f4ff-5798-43db-ba4a-f24a29919b4a |              | payment_type is required  |
  @fail
  Scenario: Validating a Discount Code That Is Not Active
    When the merchant sends a discount code that is not currently active
    Then the system should return a message saying "The discount is not currently active"
  @fail
  Scenario: Validating a Discount Code with subscriptionplan price not included in the discount code
    When the merchant sends a discount code that with subscription plan that does not include discount
    Then the system should return a message saying "The discount is not currently active"