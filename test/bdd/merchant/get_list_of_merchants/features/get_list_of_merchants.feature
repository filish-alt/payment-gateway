Feature: Retrieve List of Merchants
  As a User
  I want to Retrieve a List of Merchants
  So that I can access information about multiple merchants.

  Background:
    Given I am logged in as a system user
    And I have the "get-list-of-merchants" permission

  Scenario: Retrieve List of Merchants
    Given there are registered merchants in the system:
      | name         | merchant_name       | status | email              | phone_number | address           | license_document | license_number | tin_number | secret           | logo     | recurring | detail             | return_url                 | callback_url                 |
      | Sewasew Shop | sewasew multi midia | ACTIVE | abebe@example.com  | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456789 | merchant_secret1 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test1 Shop   | Test Merchant 2     | ACTIVE | tomas@example.com  | 0955555556   | 123 Main St, City | license.pdf      | LIC12346       | 0123456789 | merchant_secret2 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test2 Shop   | Test Merchant 3     | ACTIVE | kebede@example.com | 0955555557   | 123 Main St, City | license.pdf      | LIC12347       | 0123456789 | merchant_secret3 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test3 Shop   | Test Merchant 4     | ACTIVE | chala@example.com  | 0955555558   | 123 Main St, City | license.pdf      | LIC12348       | 0123456789 | merchant_secret4 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
    When the user sends a request to retrieve the list of merchants
    Then the user should get a list of merchants containing the following information:
      | name         | merchant_name       | status | email              | phone_number | address           | license_document | license_number | tin_number | secret           | logo     | recurring | detail             | return_url                 | callback_url                 |
      | Sewasew Shop | sewasew multi midia | ACTIVE | abebe@example.com  | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | 0123456789 | merchant_secret1 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test1 Shop   | Test Merchant 2     | ACTIVE | tomas@example.com  | 0955555556   | 123 Main St, City | license.pdf      | LIC12346       | 0123456789 | merchant_secret2 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test2 Shop   | Test Merchant 3     | ACTIVE | kebede@example.com | 0955555557   | 123 Main St, City | license.pdf      | LIC12347       | 0123456789 | merchant_secret3 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
      | Test3 Shop   | Test Merchant 4     | ACTIVE | chala@example.com  | 0955555558   | 123 Main St, City | license.pdf      | LIC12348       | 0123456789 | merchant_secret4 | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
