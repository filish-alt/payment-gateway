Feature: Update Price Config
  As a User
  I want to update price config
  So that I can update price config


  @Passed
  # Scenario: Update price configuration should success
  #   Given There is registered price configuration:
  #     | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
  #     | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | NO                       |
  #   And I want to update price configuration with:
  #     | name   | amount | expiration               | frequency | immediate_cancel_require |
  #     | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      | YES                      |
  #   When the user send update price config request
  #   Then price config should be updated
  #   And the response should be:
  #     | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
  #     | Plan 2 | Basic Plan with limited features | 100    | 2024-08-20T12:00:00.000Z | WEEK      | 10h          | 1               | 1                  | YES                      |

  # @Failed
  # Scenario: Update price configuration should failed when price config not found
  #   Given There is registered price configuration:
  #     | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
  #     | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | YES                      |
  #   When the user sends update price config request "Plan 2"
  #   Then the request should be failed with status code


  Scenario: Update price configuration should failed invalid input
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | YES                      |
    And I want to update price configuration with:
      | name   | amount   | expiration   | frequency   | immediate_cancel_require   | recurring_cycle   | frequency_interval   | immediate_cancel_require   | grace_period   |
      | <name> | <amount> | <expiration> | <frequency> | <immediate_cancel_require> | <recurring_cycle> | <frequency_interval> | <immediate_cancel_require> | <grace_period> |
    When the user send update price config request
    Then the request should be failed
    Then the system should display error "<message>"

    Examples:
      | name   | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require | immediate_cancel_require | message                                         |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEKS     |              | 1               | 1                  | YES                      | YES                      | frequency must be among DAY,WEEK,MONTH and YEAR |
      | Plan 2 | -100   | 2024-08-20T12:00:00.000Z | WEEK      |              | 1               | 1                  | YES                      | YES                      | amount should be grater than 0                  |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      |              | -10             | 1                  | YES                      | YES                      | recurring cycle should be grater than 0         |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      |              | 10              | -10                | YES                      | YES                      | frequency interval should be grater than 0      |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      | test         | 10              | 10                 | YES                      | YES                      | invalid grace period                            |
