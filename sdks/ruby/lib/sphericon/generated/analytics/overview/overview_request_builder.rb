# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require_relative "../../models/models"

module Sphericon
  module Generated
    module Analytics
      module Overview
        # Builds and executes requests for operations under #analytics#overview
        class OverviewRequestBuilder < MicrosoftKiotaAbstractions::BaseRequestBuilder
          # Instantiates a new OverviewRequestBuilder and sets the default values.
          # @param path_parameters Path parameters for the request
          # @param request_adapter The request adapter to use to execute the requests.
          # @return a void
          def initialize(path_parameters, request_adapter)
            super(path_parameters, request_adapter, "{+baseurl}/analytics/overview{?from,interval,to}")
          end

          # Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a Fiber of analytics_overview_resource
          def get(request_configuration = nil)
            request_info = to_get_request_information(request_configuration)
            error_mapping = {}
            error_mapping["429"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            error_mapping["XXX"] = ->(pn) { Sphericon::Generated::Models::ProblemDetails.create_from_discriminator_value(pn) }
            @request_adapter.send_async(request_info, ->(pn) { Sphericon::Generated::Models::AnalyticsOverviewResource.create_from_discriminator_value(pn) }, error_mapping)
          end

          # Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
          # @param request_configuration Configuration for the request such as headers, query parameters, and middleware options.
          # @return a request_information
          def to_get_request_information(request_configuration = nil)
            request_info = MicrosoftKiotaAbstractions::RequestInformation.new
            unless request_configuration.nil?
              request_info.add_headers_from_raw_object(request_configuration.headers)
              request_info.set_query_string_parameters_from_raw_object(request_configuration.query_parameters)
              request_info.add_request_options(request_configuration.options)
            end
            request_info.url_template = @url_template
            request_info.path_parameters = @path_parameters
            request_info.http_method = :GET
            request_info.headers.try_add("Accept", "application/json")
            request_info
          end

          # Returns a request builder with the provided arbitrary URL. Using this method means any other path or query parameters are ignored.
          # @param raw_url The raw URL to use for the request builder.
          # @return a overview_request_builder
          def with_url(raw_url)
            raise StandardError, "raw_url cannot be null" if raw_url.nil?

            OverviewRequestBuilder.new(raw_url, @request_adapter)
          end

          # Read how the Workspace did over a period and over as many days just before it: Contacts,revenue, and for each Channel what was sent, opened, clicked, lost and earned. Without dates itis the last 30 days, today included. Never add up or average a rate of two Channels, and tell`revenue`, all the sales, from `attributedRevenue`, the ones messages led to. To compare calendarmonths, ask once for all of them with `interval=month`. Needs the analytics:read scope.
          class OverviewRequestBuilderGetQueryParameters
            # The first Report day, a date in the Workspace time zone. Without it, the 30 days that end on `to`.
            attr_accessor :from

            # Adds `series`, the same figures by day (a period of at most 92 days), week or month. The first and the last may be cut by the period.
            attr_accessor :interval

            # The last Report day, included, at most 366 days from `from`. Not after today, and today without it.
            attr_accessor :to
          end
        end
      end
    end
  end
end
