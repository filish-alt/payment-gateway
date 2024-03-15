Feature: Add Config

    As Auser
    I want to add config
    SO That I can use it in the system

    Background:
        Given I am logged in as a system user
        And I have the "add-config" permission

    @Successful
    Scenario: Successful add config
        Given the user provide the following information:
            | max_payout | min_payout | tax | vat | service_fee |custom_service_fee |
            | 1000       | 100        | 10  | 10  | 10          |10          |
        When the user sends add config request
        Then the system should create a config with the provided information
        And the system should return the config information


    @Failed
    Scenario:Add config with invalid information should fail
        Given the user provide the following information:
            | max_payout   | min_payout   | tax   | vat   |service_fee   | custom_service_fee   |
            | <max_payout> | <min_payout> | <tax> | <vat> |<service_fee> | <custom_service_fee> |
        When the user sends add config request
        Then add config request should fail
        And the system should return "<error_message>"

        Examples:
            | max_payout | min_payout | tax | vat | service_fee |custom_service_fee | error_message                                   |
            | -10        | 100        | 10  | 10  | 10          |10          | invalid maximum payout provided                        |
            | 1000       | -10        | 10  | 10  | 10          |10          | payout must be greater than or equal to 1              |
            | 1000       | 100        | -10 | 10  | 10          |10          | tax must be greater than or equal to 1                 |
            | 1000       | 100        | 10  | -10 | 10          |10          | vat must be greater than or equal to 1                 |
            | 1000       | 100        | 10  | 10  | -10         |10          | service fee percent must be greater than or equal to 1 |
            | 1000       | 100        | 10  | 10  | 10          |-10          | custom service fee percent must be greater than or equal to 1|