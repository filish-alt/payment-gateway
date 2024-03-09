Feature: List Configs

    As Auser
    I want to list configs
    SO That I can use it in the system

    Background:
        Given I am logged in as a system user
        And I have the "get-configs" permission

    @Successful
    Scenario: Successful get the list of configs
        Given there are list of configs in the system:
            | max_payout | min_payout | tax | vat | service_fee | custom_service_fee | status   |
            | 1000       | 100        | 10  | 10  | 10          | 10          | ACTIVE   |
            | 1000       | 100        | 10  | 10  | 10          | 10          | INACTIVE |
            | 1000       | 100        | 10  | 10  | 10          | 10          | INACTIVE |
            | 1000       | 100        | 10  | 10  | 10          | 10          | INACTIVE |
        When the user sends get configs list request
        Then the system should return the list of configs
        And the configs list should match with the list of configs in the system