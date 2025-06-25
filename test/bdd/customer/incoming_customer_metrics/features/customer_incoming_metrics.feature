Feature: Incoming Customer Metrics
  As a merchant
  I want to get metrics about incoming customers in different time windows (1 day, 7 days, 15 days, 1 month, 1 year)
  So that I can track customer acquisition trends

  Background:
    Given A merchant is registered in the system
        | name                | status | merchant_name | email             | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
        | Sewasew Multi Media | ACTIVE | Abebe         | abebe@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456780 | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    And I am logged in as a merchant user
    And I have the "view-customer-metrics" permission

  @Successful
  Scenario: Get incoming customer metrics for valid time window
    Given I have 5 customers created in the current time window
    And I have 3 customers created in the previous time window
    When I request incoming customer metrics for merchant "merchant_id" with time_label "1 day"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 5             | 3              | 2    | 66.67    |

  Scenario: Get incoming customer metrics for valid time window
    Given I have 0 customers created in the current time window
    And I have 0 customers created in the previous time window
    When I request incoming customer metrics for merchant "merchant_id" with time_label "1 day"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 0             | 0              | 0    | 0.0      |

  Scenario: Get incoming customer metrics for valid time window
    Given I have 4 customers created in the current time window
    And I have 0 customers created in the previous time window
    When I request incoming customer metrics for merchant "merchant_id" with time_label "1 day"
    Then the response should contain:
      | count_current | count_previous | diff | pct_diff |
      | 4             | 0              | 4    | 400.0    |

  @Failed
  Scenario: Request with unsupported time label
    When I request incoming customer metrics for merchant "merchant_id" with time_label "2 days"
    Then the system should display error "unsupported timeLabel: 2 days"
