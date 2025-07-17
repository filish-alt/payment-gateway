Feature: Active Subscribers Metrics
  As a merchant
  I want to get metrics about active subscribers in custom time windows
  So that I can track subscription engagement trends

  Background:
    Given A merchant is registered in the system
      | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
      | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "view-active-subscribers-metrics" permission

  @Successful
  Scenario: 1-day window, some previous data
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 5             | 3              | 2    | 66.67    |

  @Successful
  Scenario: 7-day window, some previous data
    Given I have 14 active subscribers in the current 7-day window
    And I have 10 active subscribers in the previous 7-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 14            | 10             | 4    | 40.00    |

  @Successful
  Scenario: 15-day window, some previous data
    Given I have 30 active subscribers in the current 15-day window
    And I have 20 active subscribers in the previous 15-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 30            | 20             | 10   | 50.00    |

  @Successful
  Scenario: 30-day window (1 month), some previous data
    Given I have 60 active subscribers in the current 30-day window
    And I have 30 active subscribers in the previous 30-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 60            | 30             | 30   | 100.00   |

  @Successful
  Scenario: 365-day window (1 year), some previous data
    Given I have 365 active subscribers in the current 365-day window
    And I have 100 active subscribers in the previous 365-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 365           | 100            | 265  | 265.00   |

  @Successful
  Scenario: Zero active subscribers in both windows
    Given I have 0 active subscribers in the current 7-day window
    And I have 0 active subscribers in the previous 7-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 0             | 0              | 0    | 0.00     |

  @Successful
  Scenario: Decrease in active subscribers
    Given I have 8 active subscribers in the current 7-day window
    And I have 12 active subscribers in the previous 7-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 8             | 12             | -4   | -33.33   |

  @Successful
  Scenario: No previous data
    Given I have 10 active subscribers in the current 7-day window
    And I have 0 active subscribers in the previous 7-day window
    When I request active subscribers metrics for merchant "merchant_id"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 10            | 0              | 10   | 1000.00  |

  @Failed
  Scenario: Missing interval parameter
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" without the "interval" parameter
    Then the system should display error "unable to bind missing query parameters"

  @Failed
  Scenario: Current window less than 1 day
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | interval          | 1                    |
      | curr_window_start | 2025-06-26T00:00:00Z |
      | curr_window_end   | 2025-06-26T12:00:00Z |
      | prev_window_start | 2025-06-25T00:00:00Z |
      | prev_window_end   | 2025-06-26T00:00:00Z |
    Then the system should display error "current: window must span at least 1 day."

  @Failed
  Scenario: Previous window less than 1 day
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | prev_window_start | 2025-06-25T00:00:00Z |
      | prev_window_end   | 2025-06-25T12:00:00Z |
    Then the system should display error "previous: window must span at least 1 day."

  @Failed
  Scenario: Previous window ends after current window start
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | interval          | 1                    |
      | curr_window_start | 2025-06-26T00:00:00Z |
      | curr_window_end   | 2025-06-27T00:00:00Z |
      | prev_window_start | 2025-06-25T12:00:00Z |
      | prev_window_end   | 2025-06-26T12:00:00Z |
    Then the system should display error "previous: end date must be before current start date."

  @Failed
  Scenario: Current window start after end
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | curr_window_start | 2025-06-26T12:00:00Z |
      | curr_window_end   | 2025-06-26T00:00:00Z |
      | prev_window_start | 2025-06-25T12:00:00Z |
      | prev_window_end   | 2025-06-26T12:00:00Z |
    Then the system should display error "current: start date must be before end date."

  @Failed
  Scenario: Previous window start after end
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | prev_window_start | 2025-06-25T12:00:00Z |
      | prev_window_end   | 2025-06-25T00:00:00Z |
    Then the system should display error "previous: start date must be before end date."

  @Failed
  Scenario: Current window start equals end
    Given I have 5 active subscribers in the current 1-day window
    And I have 3 active subscribers in the previous 1-day window
    When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
      | parameter         | value                |
      | curr_window_start | 2025-06-26T00:00:00Z |
      | curr_window_end   | 2025-06-26T00:00:00Z |
      | prev_window_start | 2025-06-24T12:00:00Z |
      | prev_window_end   | 2025-06-25T12:00:00Z |
    Then the system should display error "current: start date must be before end date."

@Failed
Scenario: Previous window start equals end
  Given I have 5 active subscribers in the current 1-day window
  And I have 3 active subscribers in the previous 1-day window
  When I request active subscribers metrics for merchant "merchant_id" with arbitrary parameters:
    | parameter         | value                |
    | prev_window_start | 2025-06-25T00:00:00Z |
    | prev_window_end   | 2025-06-25T00:00:00Z |
  Then the system should display error "previous: start date must be before end date."
