Feature: Initializa new payment
    As a payment method
            I want to ask token
                So that to send biller request to pg

    Background:
        Given A merchant is registered in the system
            | name                | status | merchant_name | email            | phone_number | address           | license_document | license_number | tin_number | secret          | logo     | recurring | detail             | return_url                 | call_back_url                |
            | sewasew multi media | ACTIVE | abebe         | john@example.com | 0955555555   | 123 Main St, City | license.pdf      | LIC12345       | TIN67890   | merchant_secret | logo.png | yes       | Small retail store | https://example.com/return | https://example.com/callback |
            And I am logged in as a merchant user
            And Generate merchant payment key successfully

    Scenario: Generate biller token
        When I request to generate biller token
        Then I should see biller token details
    Scenario: send Query request
        When I request to generate biller token
            And I send Query request
        Then I should see success Query response
    Scenario: send Payment request
        When I request to generate biller token
            And I send Query request
            And I send Payment request
        Then I should see success Payment response
    @Failed
    Scenario: send Failed Query request
        When I request to generate biller token
            And I send Query request with invalid token
        Then I should see failed Query response
    Scenario Outline: send Failed Token Request
        When I request to generate biller token with the following details
            | grant_type   | client_id   | client_secret   | scope   |
            | <grant_type> | <client_id> | <client_secret> | <scope> |
        Then I should see failed Token response with error message "<error_message>"
    Examples:
        | grant_type         | client_id                            | client_secret | scope            | error_message          |
        |                    | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | secret        | Unified_Outgoing | grant_type is required |
        | client_credentials |                                      | secret        | Unified_Outgoing | client_id is required  |
        | client_credentials | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | secret        |                  | scope is required      |
    Scenario Outline: send Failed Query request
        When I request to generate biller token
            And I send Query request with the following details
                | Destination_Api_Name   | End_To_End_Txn_Id   | Bill_Id   | Phone_No   |
                | <Destination_Api_Name> | <End_To_End_Txn_Id> | <Bill_Id> | <Phone_No> |
        Then I should see failed Query response with error message "<error_message>"
    Examples:
        | Destination_Api_Name | End_To_End_Txn_Id                    | Bill_Id      | Phone_No     | error_message                    |
        |                      | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | 251911111111 | 251911111111 | Destination_Api_Name is required |
        | THIRD PARTY_QUERY    |                                      | 251911111111 | 251911111111 | End_To_End_Txn_Id is required    |
        | THIRD PARTY_QUERY    | 9cbb3e39-c365-4bd6-aba4-fad479193f68 |              | 251911111111 | Bill_Id is required              |
        | THIRD PARTY_QUERY    | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | 251911111111 |              | Phone_No is required             |

    Scenario Outline: send Failed Payment Request
        When I request to generate biller token
            And I send Query request
            And I send Payment request with the following details
                | Destination_Api_Name   | End_To_End_Txn_Id   | Bill_Id   | Phone_No   | Amount   |
                | <Destination_Api_Name> | <End_To_End_Txn_Id> | <Bill_Id> | <Phone_No> | <Amount> |
        Then I should see failed Payment response with error message "<error_message>"
    Examples:
        | Destination_Api_Name | End_To_End_Txn_Id                    | Bill_Id      | Phone_No     | Amount | error_message                    |
        |                      | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | 251911111111 | 251911111111 | 100    | Destination_Api_Name is required |
        | THIRD PARTY_PAYMENT  |                                      | 251911111111 | 251911111111 | 100    | End_To_End_Txn_Id is required    |
        | THIRD PARTY_PAYMENT  | 9cbb3e39-c365-4bd6-aba4-fad479193f68 |              | 251911111111 | 100    | Bill_Id is required              |
        | THIRD PARTY_PAYMENT  | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | 251911111111 |              | 100    | Phone_No is required             |
        | THIRD PARTY_PAYMENT  | 9cbb3e39-c365-4bd6-aba4-fad479193f68 | 251911111111 | 251911111111 |        | Amount is required               |