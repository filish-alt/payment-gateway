Feature: Delete Price Config
  As a User
  I want to delete subscription config
  SO That subscription config will not be accessable by the user
  Background:
    Given there is a merchant in the system
    And I am logged in as a merchant user
    And I have the "delete-price-config" permission
  @Passed
  Scenario: Delete price configuration Success senario
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 1               | 1                  | YES                      |
    When when the user send delete price config request
    Then price config should be deleted

  @Failed
  Scenario: Delete price configuration should failed
    Given The price is not registered in the system
    When when the user send delete price config request
    Then the request for delete price config should be failed