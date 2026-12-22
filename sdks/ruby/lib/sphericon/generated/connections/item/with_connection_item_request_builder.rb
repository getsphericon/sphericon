# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"
require_relative "./authorization/authorization_request_builder"
require_relative "./checks/checks_request_builder"
require_relative "./customer_import/customer_import_request_builder"
require_relative "./dependencies/dependencies_request_builder"
require_relative "./event_import/event_import_request_builder"
require_relative "./order_import/order_import_request_builder"
require_relative "./pause/pause_request_builder"
require_relative "./resume/resume_request_builder"
require_relative "./sender_options/sender_options_request_builder"
require_relative "./store_order_deliveries/store_order_deliveries_request_builder"
require_relative "./topic_subscriptions/topic_subscriptions_request_builder"

module Sphericon
  module Generated
    module Connections
      module Item
        # Builds and executes requests for operations under #connections#{connectionId}
        class WithConnectionItemRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # The authorization property
          def authorization
            Sphericon::Generated::Connections::Item::Authorization::AuthorizationRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The checks property
          def checks
            Sphericon::Generated::Connections::Item::Checks::ChecksRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The customerImport property
          def customer_import
            Sphericon::Generated::Connections::Item::CustomerImport::CustomerImportRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The dependencies property
          def dependencies
            Sphericon::Generated::Connections::Item::Dependencies::DependenciesRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The eventImport property
          def event_import
            Sphericon::Generated::Connections::Item::EventImport::EventImportRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The orderImport property
          def order_import
            Sphericon::Generated::Connections::Item::OrderImport::OrderImportRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The pause property
          def pause
            Sphericon::Generated::Connections::Item::Pause::PauseRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The resume property
          def resume
            Sphericon::Generated::Connections::Item::Resume::ResumeRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The senderOptions property
          def sender_options
            Sphericon::Generated::Connections::Item::SenderOptions::SenderOptionsRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The storeOrderDeliveries property
          def store_order_deliveries
            Sphericon::Generated::Connections::Item::StoreOrderDeliveries::StoreOrderDeliveriesRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # The topicSubscriptions property
          def topic_subscriptions
            Sphericon::Generated::Connections::Item::TopicSubscriptions::TopicSubscriptionsRequestBuilder.new(@path_parameters, @request_adapter)
          end

          # Instantiates a new WithConnectionItemRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/connections/{connectionId}")
          end

          # Remove an unused Connection and its authorization.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of void
          def delete(request_configuration = nil)
            request_info = to_delete_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_no_response_content_async(request_info, error_mapping)
          end

          # Read a Connection's metadata.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of connection_resource
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::ConnectionResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
          # @param body Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of connection_resource
          def patch(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = to_patch_request_information(body, request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::ConnectionResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Remove an unused Connection and its authorization.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_delete_request_information(request_configuration = nil)
            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :DELETE
            request_info.headers.try_add("Accept", "application/problem+json")
            request_info
          end

          # Read a Connection's metadata.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_get_request_information(request_configuration = nil)
            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :GET
            request_info.headers.try_add("Accept", "application/json")
            request_info
          end

          # Update a Connection. New credentials are checked with the Provider like a new account's: a rejection answers 400 with a field error at `/authorization`. A rename sends none and is not checked.
          # @param body Update the Connection's name and Provider limit. Supplied settings are verified for the same Provider account before saving.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_patch_request_information(body, request_configuration = nil)
            raise StandardError, "body cannot be null" if body.nil?

            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.set_content_from_parsable(@request_adapter, "application/merge-patch+json", body)
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :PATCH
            request_info.headers.try_add("Accept", "application/json")
            request_info
          end

          # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
          # @param raw_url The raw URL to use for the request builder.
          # @return a with_connection_item_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            WithConnectionItemRequestBuilder.new(raw_url, @request_adapter)
          end
        end
      end
    end
  end
end
