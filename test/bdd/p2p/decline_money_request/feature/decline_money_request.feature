Feature: Decline Money Request
  As a user of the payment system
  I want to decline money requests sent to me
  So that I can reject unwanted money requests and provide feedback to requesters

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                | phone_number | wallet_id                                 |
      | recipient | John       | M           | Doe       | john4.doe@test.com   | 1234567897   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | sender    | Jane       | S           | Smith     | jane4.smith@test.com | 4234567897   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |

  Scenario: Successfully decline a pending money request with reason
    Given I am authenticated as user "recipient"
    And I have a pending money request:
      | sender_user_id | amount | note            | status  |
      | sender         | 100.00 | For lunch money | PENDING |
    When I decline the money request with reason "Not needed anymore"
    Then the request should succeed with status code 200
    And the money request should be updated to declined status
    And the returned money request should have the original data

  Scenario: Decline money request with invalid request ID
    Given I am authenticated as user "recipient"
    When I decline money request with invalid ID "invalid-uuid" and reason "Invalid request"
    Then the request should fail with status code 400
    And I should get error message "invalid request ID"

  Scenario: Decline already declined money request
    Given I am authenticated as user "recipient"
    And I have a declined money request:
      | sender_user_id | amount | note            | status   |
      | sender         | 100.00 | For lunch money | DECLINED |
    When I decline the money request with reason "Already cancelled"
    Then the request should fail with status code 400
    And I should get error message "request has already been declined"

  Scenario: Decline pending money request
    Given I am authenticated as user "recipient"
    And I have a pending money request:
      | sender_user_id | amount | note            | status  |
      | sender         | 100.00 | For lunch money | PENDING |
    When I decline the money request with reason "Changed my mind"
    Then the request should succeed with status code 200
    And the money request should be updated to declined status
