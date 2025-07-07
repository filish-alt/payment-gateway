Feature: Incoming Customer Metrics
  As a merchant
  I want to get metrics about incoming customers in custom time windows
  So that I can track customer acquisition trends

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "view-customer-metrics" permission

  @Successful
  Scenario: 1-day window, some previous data
    Given I have 5 customers created in the current 1-day window
    And I have 3 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 5             | 3              | 2    | 66.67    |

  @Successful
  Scenario: 7-day window, some previous data
    Given I have 14 customers created in the current 7-day window
    And I have 10 customers created in the previous 7-day window
    When I request incoming customer metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 14            | 10             | 4    | 40.00    |

  @Successful
  Scenario: 15-day window, some previous data
    Given I have 30 customers created in the current 15-day window
    And I have 20 customers created in the previous 15-day window
    When I request incoming customer metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 30            | 20             | 10   | 50.00    |

  @Successful
  Scenario: 1-month window (30 days), some previous data
    Given I have 60 customers created in the current 30-day window
    And I have 30 customers created in the previous 30-day window
    When I request incoming customer metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 60            | 30             | 30   | 100.00   |

  @Successful
  Scenario: 1-year window (365 days), some previous data
    Given I have 365 customers created in the current 365-day window
    And I have 100 customers created in the previous 365-day window
    When I request incoming customer metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 365           | 100            | 265  | 265.00   |

  # @Failed
  # Scenario: interval mismatch error
  #   Given I have 4 customers created in the current 1-day window
  #   And I have 2 customers created in the previous 1-day window
  #   When I request incoming customer metrics for merchant "merchant_id" with invalid interval 2
  #   Then the system should display error "interval (2) must equal days between start/end of both windows (got current=1, previous=1)"

  @Failed
  Scenario: Missing interval parameter
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" without the "interval" parameter
    Then the system should display error "unable to bind missing query parameters"

  @Failed
  Scenario: Current window less than 1 day
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | curr_window_start| 2025-06-26T00:00:00Z  |
      | curr_window_end  | 2025-06-26T12:00:00Z  |
    Then the system should display error "current window must span at least 1 day"

  @Failed
  Scenario: Previous window less than 1 day
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | prev_window_start| 2025-06-25T00:00:00Z  |
      | prev_window_end  | 2025-06-25T12:00:00Z  |
      Then the system should display error "previous window must span at least 1 day"

  @Failed
  Scenario: Previous window ends after current window start
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                 |
      | interval         | 1                     |
      | curr_window_start| 2025-06-26T00:00:00Z  |
      | curr_window_end  | 2025-06-27T00:00:00Z  |  # 1 day
      | prev_window_start| 2025-06-25T12:00:00Z  |  # Start 12 hours earlier
      | prev_window_end  | 2025-06-26T12:00:00Z  |  # 12 hours after curr_window_start
    Then the system should display error "previous window must end at or before current window start"

  @Failed
  Scenario: Current window start after end
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | curr_window_start| 2025-06-26T12:00:00Z  |
      | curr_window_end  | 2025-06-26T00:00:00Z  |
    Then the system should display error "current window start must be before end"

  @Failed
  Scenario: Previous window start after end
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | prev_window_start| 2025-06-25T12:00:00Z  |
      | prev_window_end  | 2025-06-25T00:00:00Z  |
    Then the system should display error "previous window start must be before end"

  @Failed
  Scenario: Current window start equals end
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | curr_window_start| 2025-06-26T00:00:00Z  |
      | curr_window_end  | 2025-06-26T00:00:00Z  |
    Then the system should display error "current window start must be before end"

  @Failed
  Scenario: Previous window start equals end
    Given I have 4 customers created in the current 1-day window
    And I have 2 customers created in the previous 1-day window
    When I request incoming customer metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter        | value                  |
      | prev_window_start| 2025-06-25T00:00:00Z  |
      | prev_window_end  | 2025-06-25T00:00:00Z  |
    Then the system should display error "previous window start must be before end"