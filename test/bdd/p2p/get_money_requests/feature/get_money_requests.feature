Feature: Get Money Requests
  As a user of the payment system
  I want to retrieve money requests sent to me
  So that I can review and respond to pending money requests

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number | wallet_id                                 |
      | recipient | John       | M           | Doe       | john2.doe@test.com    | 1234567899   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | sender1   | Jane       | S           | Smith     | jane2.smith@test.com  | 4234567894   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | sender2   | Bob        | T           | Johnson   | bob2.johnson@test.com | 7234567893   | 1002-3e8395e8-c554-45b2-b87c-0751507cd55b |

  Scenario: Successfully get money requests with existing requests
    Given I am authenticated as user "recipient"
    And I have received the following money requests:
      | sender_user_id | amount | note              | status  |
      | sender1        | 100.00 | For lunch money   | PENDING |
      | sender2        | 50.00  | Payment for books | PENDING |
    When I request to get my money requests with query:
      | limit | offset |
      | 10    | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 2 money requests
    And the money requests should be ordered by creation date

  Scenario: Successfully get money requests with pagination
    Given I am authenticated as user "recipient"
    And I have received the following money requests:
      | sender_user_id | amount | note                | status  |
      | sender1        | 100.00 | For lunch money 1   | PENDING |
      | sender2        | 50.00  | Payment for books 1 | PENDING |
      | sender1        | 75.00  | For dinner money    | PENDING |
    When I request to get my money requests with query:
      | limit | offset |
      | 2     | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 2 money requests
    When I request to get my money requests with query:
      | limit | offset |
      | 2     | 2      |
    Then the request should succeed with status code 200
    And I should get a list of 1 money requests

  Scenario: Get money requests when no requests exist
    Given I am authenticated as user "recipient"
    When I request to get my money requests with query:
      | limit | offset |
      | 10    | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 0 money requests

  Scenario: Get money requests filters only pending requests
    Given I am authenticated as user "recipient"
    And I have received the following money requests:
      | sender_user_id | amount | note              | status   |
      | sender1        | 100.00 | For lunch money   | PENDING  |
      | sender2        | 50.00  | Payment for books | PENDING  |
      | sender1        | 75.00  | For dinner money  | CANCELED |
    When I request to get my money requests with query:
      | limit | offset |
      | 10    | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 3 money requests
