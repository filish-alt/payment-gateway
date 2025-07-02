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
    Given I have 15 customers with payment history in the system
    When I request top spending customers for merchant "merchant_id"
    Then the response should contain 10 customers
    And the customers should be ordered by total_spending descending

  @Successful
  Scenario: Pagination with 5 customers per page
    Given I have 15 customers with payment history in the system
    When I request top spending customers for merchant "merchant_id" with parameters:
      | parameter | value |
      | page      | 2     |
      | per_page  | 5     |
    Then the response should contain 5 customers
    And the response metadata should have total 15
    And the response metadata should have current page 2

  @Successful
  Scenario: Filter by payment type ONETIME
    Given I have 5 customers with payment type "ONETIME" in the system
    And I have 5 customers with payment type "RECURRING" in the system
    When I request top spending customers for merchant "merchant_id" with parameters:
      | parameter                     | value        |
      | filter[0][column_field]       | payment_type |
      | filter[0][operator_value]     | equals       |
      | filter[0][value]              | ONETIME      |
    Then the response should contain 5 customers

  @Successful
  Scenario: Filter by payment type RECURRING
    Given I have 5 customers with payment type "ONETIME" in the system
    And I have 5 customers with payment type "RECURRING" in the system
    When I request top spending customers for merchant "merchant_id" with parameters:
      | parameter                 | value        |
      | filter[0][column_field]   | payment_type |
      | filter[0][operator_value] | equals       |
      | filter[0][value]          | RECURRING    |
    Then the response should contain 5 customers

  @Failed
  Scenario: Invalid filter parameter
    When I request top spending customers for merchant "merchant_id" with parameters:
      | parameter     | value |
      | filter[0][columnField] | invalid_field |
      | filter[0][operatorValue] | equals      |
      | filter[0][value] | ONETIME          |
    Then the system should display error "invalid filter params provided"
    And the system should respond with status 400
