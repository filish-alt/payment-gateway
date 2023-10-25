Feature: Update Price Config
  As a User
  I want to update price config
  So that I can update price config


  @Passed
  Scenario: Update price configuration should success
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancell_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | NO                        |
    And I want to update price configuration with:
      | name   | amount | expiration               | frequency | immediate_cancell_require |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      | YES                       |
    When when the user send update price config request
    Then price config should be updated
    And the response should be:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancell_require |
      | Plan 2 | Basic Plan with limited features | 100    | 2024-08-20T12:00:00.000Z | WEEK      | 10h          | 1               | 1                  | YES                       |

  @Failed
  Scenario: Update price configuration should failed when price config not found
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period| recurring_cycle | frequency_interval | immediate_cancell_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h         | 1               | 1                  | YES                       |
    When when the user sends update price config request "Plan 2"
    Then the request should be failed with status code


  Scenario: Update price configuration should failed invalid input
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancell_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | YES                       |
    And I want to update price configuration with:
      | name   | amount   | expiration   | frequency   | immediate_cancell_require   |
      | <name> | <amount> | <expiration> | <frequency> | <immediate_cancell_require> |
    When when the user send update price config request
    Then the request should be failed
    Then the system should display error "<message>"

    Examples:
      | name   | amount | expiration               | frequency | immediate_cancell_require | message                                                                                    |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEKS     | YES                       | frequency must be among DAY,WEEK,MONTH and YEAR                                            |
      | Plan 2 | -100   | 2024-08-20T12:00:00.000Z | WEEK      | YES                       | amount should be grater than 0                                                             |
