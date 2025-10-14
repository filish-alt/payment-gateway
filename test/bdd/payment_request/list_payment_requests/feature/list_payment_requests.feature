Feature: List Payment Requests
  As a user of the payment system
  I want to retrieve payment requests that I sent and received
  So that I can review and manage my pending payment requests

  Background:
    Given I am registered on the system:
      | user_id   | first_name | middle_name | last_name | email                 | phone_number | wallet_id                                 |
      | recipient | John       | M           | Doe       | john2.doe@test.com    | 1234567899   | 1000-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | sender1   | Jane       | S           | Smith     | jane2.smith@test.com  | 4234567894   | 1001-3e8395e8-c554-45b2-b87c-0751507cd55b |
      | sender2   | Bob        | T           | Johnson   | bob2.johnson@test.com | 7234567893   | 1002-3e8395e8-c554-45b2-b87c-0751507cd55b |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  Scenario: Successfully list payment requests with existing requests
    Given I am authenticated as user "recipient"
    And I have received the following payment requests:
      | requester_user_id | amount | note              | status  |
      | sender1           | 100.00 | For lunch money   | PENDING |
      | sender2           | 50.00  | Payment for books | PENDING |
    When I request to list my payment requests with query:
      | per_page | page |
      | 10       | 0    |
    Then the request should succeed with status code 200
    And I should get a list of 2 payment requests
    And the payment requests should be ordered by creation date

  Scenario: Successfully list payment requests with pagination
    Given I am authenticated as user "recipient"
    And I have received the following payment requests:
      | requester_user_id | amount | note                | status  |
      | sender1           | 100.00 | For lunch money 1   | PENDING |
      | sender2           | 50.00  | Payment for books 1 | PENDING |
      | sender1           | 75.00  | For dinner money    | PENDING |
    When I request to list my payment requests with query:
      | per_page | page |
      | 2        | 0    |
    Then the request should succeed with status code 200
    And I should get a list of 2 payment requests
    When I request to list my payment requests with query:
      | per_page | page |
      | 2        | 1    |
    Then the request should succeed with status code 200
    And I should get a list of 1 payment requests

  Scenario: List payment requests when no requests exist
    Given I am authenticated as user "recipient"
    When I request to list my payment requests with query:
      | per_page | page |
      | 10       | 0    |
    Then the request should succeed with status code 200
    And I should get a list of 0 payment requests

  Scenario: List payment requests includes both sent and received requests
    Given I am authenticated as user "recipient"
    And I have sent the following payment requests:
      | payer_user_id | amount | note         | status  |
      | sender1       | 25.00  | Coffee money | PENDING |
    And I have received the following payment requests:
      | requester_user_id | amount | note              | status   |
      | sender1           | 100.00 | For lunch money   | PENDING  |
      | sender2           | 50.00  | Payment for books | DECLINED |
    When I request to list my payment requests with query:
      | per_page | page |
      | 10       | 0    |
    Then the request should succeed with status code 200
    And I should get a list of 3 payment requests

  Scenario: Filter payment requests by status
    Given I am authenticated as user "recipient"
    And I have received the following payment requests:
      | requester_user_id | amount | note              | status   |
      | sender1           | 100.00 | For lunch money   | PENDING  |
      | sender2           | 50.00  | Payment for books | PENDING  |
      | sender1           | 75.00  | For dinner money  | DECLINED |
    When I request to list my payment requests with query:
      | per_page | page | filter                                                             |
      | 10       | 0    | [{"column_field":"status","operator_value":"=","value":"PENDING"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 payment requests
    And all payment requests should have status "PENDING"

  Scenario: Search payment requests by note
    Given I am authenticated as user "recipient"
    And I have received the following payment requests:
      | requester_user_id | amount | note              | status  |
      | sender1           | 100.00 | For lunch money   | PENDING |
      | sender2           | 50.00  | Payment for books | PENDING |
      | sender1           | 75.00  | Coffee expenses   | PENDING |
    When I request to list my payment requests with query:
      | per_page | page | search |
      | 10       | 0    | lunch  |
    Then the request should succeed with status code 200
    And I should get a list of 1 payment requests
    And the first payment request should contain "lunch" in the note