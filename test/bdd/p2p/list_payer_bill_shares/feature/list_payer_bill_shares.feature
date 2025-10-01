Feature: List Payer Bill Shares
  As a user
  I want to list my bill shares (where I am the payer)
  So that I can track and manage the bills I have shared with others

  Background:
    Given I am registered on the system:
      | user_id | first_name | middle_name | last_name | email               | phone_number  | wallet_id  |
      | alice   | Alice      | Jane        | Smith     | alice@example.com   | +251911234567 | wallet-001 |
      | bob     | Bob        | John        | Doe       | bob@example.com     | +251911234568 | wallet-002 |
      | charlie | Charlie    | Michael     | Brown     | charlie@example.com | +251911234569 | wallet-003 |
      | diana   | Diana      | Rose        | Johnson   | diana@example.com   | +251911234570 | wallet-004 |
    And merchants are available:
      | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | callback_url                 |
      | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |

  Scenario: Successfully list all bill shares without filters
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status    | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE    | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE    | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | COMPLETED | 200.00 | ["diana"]          |
    When I request to list my bill shares
    Then the request should succeed with status code 200
    And I should get a list of 3 bill shares
    And the bill shares should be ordered by creation date
    And the response should contain pagination metadata

  Scenario: Successfully list bill shares with pagination
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status    | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE    | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE    | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | COMPLETED | 200.00 | ["diana"]          |
      | Coffee meetup          | EQUAL      | ACTIVE    | 50.00  | ["bob", "diana"]   |
      | Concert tickets        | CUSTOM     | ACTIVE    | 300.00 | ["charlie"]        |
    When I request to list my bill shares with query:
      | page | per_page |
      | 1    | 2        |
    Then the request should succeed with status code 200
    And I should get a list of 2 bill shares
    And the response should contain pagination metadata

  Scenario: Filter bill shares by status
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status    | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE    | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE    | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | COMPLETED | 200.00 | ["diana"]          |
      | Pizza order            | EQUAL      | CANCELED  | 60.00  | ["bob", "charlie"] |
    When I request to list my bill shares with query:
      | filter                                                            |
      | [{"column_field":"status","operator_value":"=","value":"ACTIVE"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 bill shares
    And all bill shares should have status "ACTIVE"

  Scenario: Filter bill shares by share type
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | ACTIVE | 200.00 | ["diana"]          |
      | Concert tickets        | CUSTOM     | ACTIVE | 300.00 | ["charlie"]        |
    When I request to list my bill shares with query:
      | filter                                                               |
      | [{"column_field":"share_type","operator_value":"=","value":"EQUAL"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 bill shares
    And all bill shares should have share type "EQUAL"

  Scenario: Sort bill shares by creation date
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note        | share_type | status | amount | participants       |
      | Oldest bill | EQUAL      | ACTIVE | 120.00 | ["bob", "charlie"] |
      | Middle bill | CUSTOM     | ACTIVE | 80.00  | ["bob"]            |
      | Newest bill | EQUAL      | ACTIVE | 200.00 | ["diana"]          |
    When I request to list my bill shares with query:
      | sort                                   |
      | [{"field":"created_at","sort":"desc"}] |
    Then the request should succeed with status code 200
    And I should get a list of 3 bill shares
    And the bill shares should be ordered by creation date

  Scenario: Filter bill shares by note content
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | ACTIVE | 200.00 | ["diana"]          |
    When I request to list my bill shares with query:
      | filter                                                               |
      | [{"column_field":"note","operator_value":"contains","value":"dinner"}] |
    Then the request should succeed with status code 200
    And I should get a list of 1 bill shares

  Scenario: List bill shares returns empty result for new user
    Given I am authenticated as user "alice"
    When I request to list my bill shares
    Then the request should succeed with status code 200
    And I should get a list of 0 bill shares
    And the response should contain pagination metadata

  Scenario: Invalid filter parameter should return error
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE | 120.00 | ["bob", "charlie"] |
    When I request to list my bill shares with query:
      | filter                                                                   |
      | [{"column_field":"invalid_field","operator_value":"=","value":"ACTIVE"}] |
    Then the request should fail with status code 400

  Scenario: Unauthenticated user cannot access bill shares
    When I request to list my bill shares
    Then the request should fail with status code 401

  Scenario: Complex filtering with multiple conditions
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note                   | share_type | status    | amount | participants       |
      | Restaurant dinner bill | EQUAL      | ACTIVE    | 120.00 | ["bob", "charlie"] |
      | Movie night expenses   | CUSTOM     | ACTIVE    | 80.00  | ["bob"]            |
      | Grocery shopping       | EQUAL      | COMPLETED | 200.00 | ["diana"]          |
      | Coffee meetup          | EQUAL      | ACTIVE    | 50.00  | ["bob", "diana"]   |
    When I request to list my bill shares with query:
      | filter                                                                                                                               |
      | [{"column_field":"status","operator_value":"=","value":"ACTIVE"},{"column_field":"share_type","operator_value":"=","value":"EQUAL"}] |
    Then the request should succeed with status code 200
    And I should get a list of 2 bill shares
    And all bill shares should have status "ACTIVE"
    And all bill shares should have share type "EQUAL"

  Scenario: List bill shares with custom per page limit
    Given I am authenticated as user "alice"
    And I have created the following bill shares:
      | note   | share_type | status | amount | participants       |
      | Bill 1 | EQUAL      | ACTIVE | 120.00 | ["bob", "charlie"] |
      | Bill 2 | CUSTOM     | ACTIVE | 80.00  | ["bob"]            |
      | Bill 3 | EQUAL      | ACTIVE | 200.00 | ["diana"]          |
      | Bill 4 | EQUAL      | ACTIVE | 50.00  | ["bob", "diana"]   |
      | Bill 5 | CUSTOM     | ACTIVE | 300.00 | ["charlie"]        |
    When I request to list my bill shares with query:
      | per_page |
      | 3        |
    Then the request should succeed with status code 200
    And I should get a list of 3 bill shares
    And the response should contain pagination metadata
