Feature: Creating Product Price Configuration
  As A Merchant
  I want to add subscription plans
  SO That User Can get Access to my services
  Background:
    Given there is a merchant in the system
    And I am logged in as a merchant user
    And I have the "create-price-config" permission
  Scenario: Creating a valid product price configuration
    And A Merchant needs to create Product price config with the following details:
      | name   | description                      | amount | expiration               | frequency | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 1               | 1                  | YES                      |
    When user fills in the data and hits submit
    Then priceconfig should be created with status Active

  Scenario Outline: Trying to create a price configuration with invalid data
    And A Merchant needs to create Product price config with the following details:
      | name   | description   | amount   | expiration   | frequency   | recurring_cycle   | frequency_interval   | immediate_cancel_require   |
      | <name> | <description> | <amount> | <expiration> | <frequency> | <recurring_cycle> | <frequency_interval> | <immediate_cancel_require> |
    When user fills in the data and hits submit
    Then priceconfig should not be created

    Examples:
      | name   | description                      | amount | expiration               | frequency | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 0      | 2023-08-10T12:00:00.000Z | MONTH     | 1               | 1                  | YES                      |
      | Plan 2 | Invalid frequency plan           | 15     | 2023-08-25T12:00:00.000Z | INVALID   | 3               | 1                  | YES                      |
      | Plan 3 | Invalid recurring cycle plan     | 25     | 2023-08-25T12:00:00.000Z | MONTH     | 0               | 1                  | YES                      |
      | Plan 4 | Expired expiration date plan     | 10     | 2021-01-01T12:00:00.000Z | WEEK      | 2               | 1                  | YES                      |
      | Plan 4 | Expired expiration date plan     | 10     | 2021-01-01T12:00:00.000Z | WEEK      | 2               | 0                  | YES                      |