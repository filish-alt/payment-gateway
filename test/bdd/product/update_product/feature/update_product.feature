Feature: update product
    As a user,
    I want to update a product information,
    So that it can make changes on product information.

    Background:
        Given a product has been registered in the system
            | name                | status | upgrade_policy | description         |
            | sewasew multi midia | ACTIVE | ADDED          | sewasew multi midia |
        And I am logged in as a merchant user
        And I have the "update-product-detail" permission
    @success
    Scenario: successfuly update product
        Given I fill out the following details about the product
            | description                      | upgrade_policy |
            | sewasew multi midia music stream | OVERWRITE      |
        When I send a request to update the product
        Then product should be updated successfully

    @failure
    Scenario Outline: update product should faild
        Given I fill out the following details about the product
            | name   | status   | upgrade_policy   |
            | <name> | <status> | <upgrade_policy> |
        When I send a request to update the product
        Then the system should return error message "<error_message>"
        Examples:
            | name | status   | upgrade_policy | error_message                   |
            |      | test     | OVERWRITE      | invalid product status provided |
            |      | INACTIVE | test           | invalid upgrade policy provided |