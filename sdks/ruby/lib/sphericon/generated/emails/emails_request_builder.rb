# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../models/models"
require_relative "./lint/lint_request_builder"
require_relative "./schema/schema_request_builder"

module Sphericon
  module Generated
    module Emails
      # Builds and executes requests for operations under #emails
      class EmailsRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
        # The lint property
        def lint
          Sphericon::Generated::Emails::Lint::LintRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # The schema property
        def schema
          Sphericon::Generated::Emails::Schema::SchemaRequestBuilder.new(@path_parameters, @request_adapter)
        end

        # Instantiates a new EmailsRequestBuilder and sets the default values.
        # @param path_parameters Path parameters for the request
        # @param request_adapter The request adapter to use to execute the requests.
        # @return a void
        def initialize(path_parameters, request_adapter)
          super(path_parameters, request_adapter, "{+baseurl}/emails")
        end

        # Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
        # @param body Send a single transactional email by rendering a referenced template.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a Fiber of message_resource
        def post(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = to_post_request_information(body, request_configuration)
          error_mapping = {}
          error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
          @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::MessageResource.create_from_discriminator_value(pn) }, error_mapping)
        end

        # Send a transactional email and answer `202` with the Message once the send is made, notqueued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`reads it again as it moves. The referenced Template's currentcontent is rendered with the supplied variables at send time. Respects the workspaceSuppression list (a suppressed destination answers a Message with status `skipped` and`skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries nosending source.Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Messagethe first request made (its recorded answer, or its current state when the answer was lostafter the send) and sends no second email, a key whose first request is still in flightreturns `409`, and a key repeated with a different body returns `422`. A request without akey sends each time.A provider that did not take the message answers `503`: nothing was sent and the send is notqueued, so send it again; the key is freed for that retry.
        # @param body Send a single transactional email by rendering a referenced template.
        # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
        # @return a request_information
        def to_post_request_information(body, request_configuration = nil)
          raise StandardError, "body cannot be null" if body.nil?

          request_info = MicrosoftKiotaAbstractions::RequestInformation.new
          unless request_configuration.nil?
            request_info.add_headers_from_raw_object(request_configuration.headers)
            request_info.add_request_options(request_configuration.options)
          end
          request_info.set_content_from_parsable(@request_adapter, "application/json", body)
          request_info.url_template = @url_template
          request_info.path_parameters = @path_parameters
          request_info.http_method = :POST
          request_info.headers.try_add("Accept", "application/json")
          request_info
        end

        # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
        # @param raw_url The raw URL to use for the request builder.
        # @return a emails_request_builder
        def with_url(raw_url)
          raise StandardError, "raw_url cannot be null" if raw_url.nil?

          EmailsRequestBuilder.new(raw_url, @request_adapter)
        end
      end
    end
  end
end
