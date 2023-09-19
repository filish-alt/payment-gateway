Feature: Delete Price Config
  As a User
  I want to delete subscription config
  SO That subscription config will not ben accessable by the user

  Scenario: Delete price configuration Success senario
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 1               | 1                  | YES                      |
    When when the user send delete price config request
    Then price config should be deleted

  