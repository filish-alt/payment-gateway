Feature: Top Spending Customers
  As a merchant
  I want to get a list of my top spending customers
  So that I can identify and reward my most valuable customers

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "view-top-spending-customers" permission

  @Successful
  Scenario: Get top 10 spending customers
    Given I create customers in the time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z"
      | count | payment_type |
      | 15    |              |
    When I request top spending customers for merchant "merchant_id" with time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z"
    Then the response should contain 10 customers
    And the customers should be ordered by total_spending descending

  @Successful
  Scenario: Pagination with 5 customers per page
    Given I create customers in the time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z"
      | count | payment_type |
      | 15    |              |
    When I request top spending customers for merchant "merchant_id" with time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z" and parameters:
      | parameter | value |
      | page      | 2     |
      | per_page  | 5     |
    Then the response should contain 5 customers
    And the response metadata should have total 15
    And the response metadata should have current page 2

  @Successful
  Scenario: Filter by payment type ONETIME
    Given I create customers in the time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z"
      | count | payment_type |
      | 5     | ONETIME      |
      | 5     | RECURRING    |
    When I request top spending customers for merchant "merchant_id" with time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z" and parameters:
      | parameter    | value   |
      | payment_type | ONETIME |
    Then the response should contain 5 customers

  @Successful
  Scenario: Filter by payment type RECURRING
    Given I create customers in the time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z"
      | count | payment_type |
      | 5     | ONETIME      |
      | 5     | RECURRING    |
    When I request top spending customers for merchant "merchant_id" with time window "2024-01-01T00:00:00Z" to "2024-12-31T23:59:59Z" and parameters:
      | parameter    | value     |
      | payment_type | RECURRING |
    Then the response should contain 5 customers

  @Failed
  Scenario: Invalid time window
    When I request top spending customers for merchant "merchant_id" with time window "2024-12-31T23:59:59Z" to "2024-01-01T00:00:00Z"
    Then the system should display error "end_time must be after start_time"
    And the system should respond with status 400

  @Failed
  Scenario: Missing required parameters
    When I request top spending customers for merchant "merchant_id" with parameters:
      | parameter | value |
      | page      | 1     |
    Then the system should display error "start_time is required"
    And the system should respond with status 400
