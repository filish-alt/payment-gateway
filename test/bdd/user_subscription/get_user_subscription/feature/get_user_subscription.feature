Feature: Get User Subscription by ID
  As a user
  I want to retrieve my subscription details by providing its ID
  So that I can manage my subscription effectively

  Background:
    Given the product has the following subscription plans:
       | name   | description                      | amount | expiration                  | frequency | recurring_cycle | immediate_cancell_require |
      | Plan 1 | Basic Plan with limited features | 10     | 2022-11-25T12:02:02.898098Z | MONTH     | 1               | YES                       |
      | Plan 2 | Standard Plan with more features | 20     | 2022-11-25T12:02:02.898098Z | YEAR      | 3               | YES                       |
      | Plan 3 | Premium Plan with all features   | 30     | 2022-11-25T12:02:02.898098Z | WEEK      | 6               | YES                       |

  Scenario: User successfully gets their subscription by ID
    When the user requests their subscription with the valid ID
    Then the system should return the subscription details
    And the response status code should be 200

  Scenario: User provides an invalid ID
    When the user requests their subscription with an invalid ID: "<id>"
    Then the response status code should be 400 and error message should be "<message>"
    Examples:
      | id                                   | message                        |
      | fcb93edb-3017-48ce-9664-cc1e49054025 | user subscription is not found |
