Feature: Get All Available Currencies
  As A Merchant
  I want to get Available Currencies
  SO That User Can choose pay by any of the available currencies
  Scenario: Creating a valid product price configuration
    Given there are currency with the following details:
      | name                 | code | status   |
      | Ethiopian Birr       | ETB  | ACTIVE   |
      | United States Dollar | USD  | ACTIVE   |
      | Europian money       | EUR  | INACTIVE |
    When the user or merchant send request to get all currencies
    Then the only currencies with status Active could be selected
