Feature: List User Money Requests
  As a user of the payment system
  I want to list all money requests I have sent
  So that I can track my request history and manage my finances

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number | wallet_id                                 |
      | requester | John       | M           | Doe       | 3john.doe@test.com    | 9234567890   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | payer1    | Jane       | S           | Smith     | 3jane.smith@test.com  | 9234567891   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | payer2    | Bob        | T           | Johnson   | 3bob.johnson@test.com | 9234567892   | 1002-3e8395e8-c554-45b2-b87c-0751507cd55b |

  Scenario: Successfully list user money requests with existing requests
    Given I am authenticated as user "requester"
    And I have created the following money requests:
      | recipient_user_id | amount | note            | note              |
      | payer1            | 100.00 | Request to Jane | For lunch money   |
      | payer2            | 50.00  | Request to Bob  | Payment for books |
    When I request to list my money requests with query:
      | limit | offset |
      | 10    | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 2 money requests
    And the money requests should be ordered by creation date

  Scenario: Successfully list user money requests with pagination
    Given I am authenticated as user "requester"
    And I have created the following money requests:
      | recipient_user_id | amount | note              | note                |
      | payer1            | 100.00 | Request to Jane 1 | For lunch money 1   |
      | payer2            | 50.00  | Request to Bob 1  | Payment for books 1 |
      | payer1            | 75.00  | Request to Jane 2 | For dinner money    |
    When I request to list my money requests with query:
      | limit | offset |
      | 2     | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 2 money requests
    When I request to list my money requests with query:
      | limit | offset |
      | 2     | 2      |
    Then the request should succeed with status code 200
    And I should get a list of 1 money requests

  Scenario: List user money requests when no requests exist
    Given I am authenticated as user "requester"
    When I request to list my money requests with query:
      | limit | offset |
      | 10    | 0      |
    Then the request should succeed with status code 200
    And I should get a list of 0 money requests
