Feature: Get The List of customers
  As a  User
  I want to Get The List of customers
  So that I can have the list of customers with detail information

  # Scenario to get the list of customers
  Scenario: Get The List of customers successfully
    Given I am logged in and have a permission
    And there are a list of registered customers:
      | full_name     | phone_number | email                     | status |
      | abebe tasew   | 251944556677 | testCustomer1@example.com | ACTIVE |
      | kebede chala  | 251944556688 | testCustomer1@example.com | ACTIVE |
      | girum denekew | 251944556699 | testCustomer1@example.com | ACTIVE |
    When the user sends get customers list request
    Then the user should get the list of customers