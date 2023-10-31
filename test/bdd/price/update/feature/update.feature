Feature: Update Price Config
  As a User
  I want to update price config
  So that I can update price config


  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And A registered permission
      | name        | description | effect | action | resource                         | fields |
      | create role | create role | allow  | create | payment-gateway:roles:createrole | *      |
      | delete role | delete role | allow  | delete | payment-gateway:roles:deleterole | *      |
    And A role with the above permission
      | name      |
      | moderator |
    And I am logged in as a merchant user
    And I have the "update-price-config" permission

  @Passed
  Scenario: Update price configuration should success
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | NO                       |
    And I want to update price configuration with:
      | name   | amount | expiration               | frequency | immediate_cancel_require |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      | YES                      |
    When the user send update price config request
    Then price config should be updated
    And the response should be:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 2 | Basic Plan with limited features | 100    | 2024-08-20T12:00:00.000Z | WEEK      | 10h          | 1               | 1                  | YES                      |

  @Failed
  Scenario: Update price configuration should failed when price config not found
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | YES                      |
    When the user sends update price config request "Plan 2"
    Then the request should be failed with status code


  Scenario: Update price configuration should failed invalid input
    Given There is registered price configuration:
      | name   | description                      | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2024-08-20T12:00:00.000Z | MONTH     | 10h          | 1               | 1                  | YES                      |
    And I want to update price configuration with wrong input:
      | name   | amount   | expiration   | frequency   | immediate_cancel_require   | recurring_cycle   | frequency_interval   | immediate_cancel_require   | grace_period   |
      | <name> | <amount> | <expiration> | <frequency> | <immediate_cancel_require> | <recurring_cycle> | <frequency_interval> | <immediate_cancel_require> | <grace_period> |
    When the user send update price config request
    Then the request should be failed
    Then the system should display error "<message>"

    Examples:
      | name   | amount | expiration               | frequency | grace_period | recurring_cycle | frequency_interval | immediate_cancel_require | message                                         |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEKS     |              | 1               | 1                  | YES                      | frequency must be among DAY,WEEK,MONTH and YEAR |
      | Plan 2 | -100   | 2024-08-20T12:00:00.000Z | WEEK      |              | 1               | 1                  | YES                      | value must be greater than or equal to 1         |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      |              | -10             | 1                  | YES                      | recurring cycle should be grater than 0         |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      |              | 10              | -10                | YES                      | frequency interval should be grater than 0      |
      | Plan 2 | 100    | 2024-08-20T12:00:00.000Z | WEEK      | test         | 10              | 10                 | YES                      | invalid grace period                            |
