# frozen_string_literal: true

require "microsoft_kiota_abstractions"
require "microsoft_kiota_serialization_form"
require "microsoft_kiota_serialization_json"
require "microsoft_kiota_serialization_multipart"
require "microsoft_kiota_serialization_text"
require_relative "./analytics/analytics_request_builder"
require_relative "./attention/attention_request_builder"
require_relative "./audit_entries/audit_entries_request_builder"
require_relative "./automations/automations_request_builder"
require_relative "./brand_kit/brand_kit_request_builder"
require_relative "./broadcasts/broadcasts_request_builder"
require_relative "./business_event_deliveries/business_event_deliveries_request_builder"
require_relative "./captured_messages/captured_messages_request_builder"
require_relative "./confirmations/confirmations_request_builder"
require_relative "./connections/connections_request_builder"
require_relative "./contacts/contacts_request_builder"
require_relative "./custom_fields/custom_fields_request_builder"
require_relative "./destination_lookups/destination_lookups_request_builder"
require_relative "./email_broadcasts/email_broadcasts_request_builder"
require_relative "./email_lint_reports/email_lint_reports_request_builder"
require_relative "./emails/emails_request_builder"
require_relative "./engagement_tracking_consents/engagement_tracking_consents_request_builder"
require_relative "./engagement_tracking_grants/engagement_tracking_grants_request_builder"
require_relative "./engagement_tracking_refusals/engagement_tracking_refusals_request_builder"
require_relative "./enrollments/enrollments_request_builder"
require_relative "./events/events_request_builder"
require_relative "./http_step_previews/http_step_previews_request_builder"
require_relative "./initial_tokens/initial_tokens_request_builder"
require_relative "./integrations/integrations_request_builder"
require_relative "./me/me_request_builder"
require_relative "./messages/messages_request_builder"
require_relative "./preference_links/preference_links_request_builder"
require_relative "./privacy_data_exports/privacy_data_exports_request_builder"
require_relative "./privacy_erasures/privacy_erasures_request_builder"
require_relative "./providers/providers_request_builder"
require_relative "./rules/rules_request_builder"
require_relative "./segments/segments_request_builder"
require_relative "./sending_domains/sending_domains_request_builder"
require_relative "./sms_broadcasts/sms_broadcasts_request_builder"
require_relative "./sphericon::_generated"
require_relative "./suppressions/suppressions_request_builder"
require_relative "./tags/tags_request_builder"
require_relative "./telegram_broadcasts/telegram_broadcasts_request_builder"
require_relative "./templates/templates_request_builder"
require_relative "./tokens/tokens_request_builder"
require_relative "./topics/topics_request_builder"
require_relative "./tracking_domains/tracking_domains_request_builder"
require_relative "./unsubscribe_lifts/unsubscribe_lifts_request_builder"
require_relative "./unsubscribes/unsubscribes_request_builder"
require_relative "./visitors/visitors_request_builder"
require_relative "./webhook_attempts/webhook_attempts_request_builder"
require_relative "./webhooks/webhooks_request_builder"
require_relative "./workspace/workspace_request_builder"

module Sphericon
  module Generated
    # The main entry point of the SDK, exposes the configuration and the fluent API.
    class ApiClient < MicrosoftKiotaAbstractions::BaseRequestBuilder
      # The analytics property
      def analytics
        Sphericon::Generated::Analytics::AnalyticsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The attention property
      def attention
        Sphericon::Generated::Attention::AttentionRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The auditEntries property
      def audit_entries
        Sphericon::Generated::AuditEntries::AuditEntriesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The automations property
      def automations
        Sphericon::Generated::Automations::AutomationsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The brandKit property
      def brand_kit
        Sphericon::Generated::BrandKit::BrandKitRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The broadcasts property
      def broadcasts
        Sphericon::Generated::Broadcasts::BroadcastsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The businessEventDeliveries property
      def business_event_deliveries
        Sphericon::Generated::BusinessEventDeliveries::BusinessEventDeliveriesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The capturedMessages property
      def captured_messages
        Sphericon::Generated::CapturedMessages::CapturedMessagesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The confirmations property
      def confirmations
        Sphericon::Generated::Confirmations::ConfirmationsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The connections property
      def connections
        Sphericon::Generated::Connections::ConnectionsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The contacts property
      def contacts
        Sphericon::Generated::Contacts::ContactsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The customFields property
      def custom_fields
        Sphericon::Generated::CustomFields::CustomFieldsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The destinationLookups property
      def destination_lookups
        Sphericon::Generated::DestinationLookups::DestinationLookupsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The emailBroadcasts property
      def email_broadcasts
        Sphericon::Generated::EmailBroadcasts::EmailBroadcastsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The emailLintReports property
      def email_lint_reports
        Sphericon::Generated::EmailLintReports::EmailLintReportsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The emails property
      def emails
        Sphericon::Generated::Emails::EmailsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The engagementTrackingConsents property
      def engagement_tracking_consents
        Sphericon::Generated::EngagementTrackingConsents::EngagementTrackingConsentsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The engagementTrackingGrants property
      def engagement_tracking_grants
        Sphericon::Generated::EngagementTrackingGrants::EngagementTrackingGrantsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The engagementTrackingRefusals property
      def engagement_tracking_refusals
        Sphericon::Generated::EngagementTrackingRefusals::EngagementTrackingRefusalsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The enrollments property
      def enrollments
        Sphericon::Generated::Enrollments::EnrollmentsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The events property
      def events
        Sphericon::Generated::Events::EventsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The httpStepPreviews property
      def http_step_previews
        Sphericon::Generated::HttpStepPreviews::HttpStepPreviewsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The initialTokens property
      def initial_tokens
        Sphericon::Generated::InitialTokens::InitialTokensRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The integrations property
      def integrations
        Sphericon::Generated::Integrations::IntegrationsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The me property
      def me
        Sphericon::Generated::Me::MeRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The messages property
      def messages
        Sphericon::Generated::Messages::MessagesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The preferenceLinks property
      def preference_links
        Sphericon::Generated::PreferenceLinks::PreferenceLinksRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The privacyDataExports property
      def privacy_data_exports
        Sphericon::Generated::PrivacyDataExports::PrivacyDataExportsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The privacyErasures property
      def privacy_erasures
        Sphericon::Generated::PrivacyErasures::PrivacyErasuresRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The providers property
      def providers
        Sphericon::Generated::Providers::ProvidersRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The rules property
      def rules
        Sphericon::Generated::Rules::RulesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The segments property
      def segments
        Sphericon::Generated::Segments::SegmentsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The sendingDomains property
      def sending_domains
        Sphericon::Generated::SendingDomains::SendingDomainsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The smsBroadcasts property
      def sms_broadcasts
        Sphericon::Generated::SmsBroadcasts::SmsBroadcastsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The suppressions property
      def suppressions
        Sphericon::Generated::Suppressions::SuppressionsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The tags property
      def tags
        Sphericon::Generated::Tags::TagsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The telegramBroadcasts property
      def telegram_broadcasts
        Sphericon::Generated::TelegramBroadcasts::TelegramBroadcastsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The templates property
      def templates
        Sphericon::Generated::Templates::TemplatesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The tokens property
      def tokens
        Sphericon::Generated::Tokens::TokensRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The topics property
      def topics
        Sphericon::Generated::Topics::TopicsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The trackingDomains property
      def tracking_domains
        Sphericon::Generated::TrackingDomains::TrackingDomainsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The unsubscribeLifts property
      def unsubscribe_lifts
        Sphericon::Generated::UnsubscribeLifts::UnsubscribeLiftsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The unsubscribes property
      def unsubscribes
        Sphericon::Generated::Unsubscribes::UnsubscribesRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The visitors property
      def visitors
        Sphericon::Generated::Visitors::VisitorsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The webhookAttempts property
      def webhook_attempts
        Sphericon::Generated::WebhookAttempts::WebhookAttemptsRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The webhooks property
      def webhooks
        Sphericon::Generated::Webhooks::WebhooksRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # The workspace property
      def workspace
        Sphericon::Generated::Workspace::WorkspaceRequestBuilder.new(@path_parameters, @request_adapter)
      end

      # Instantiates a new ApiClient and sets the default values.
      # @param backing_store The backing store to use for the models.
      # @param request_adapter The request adapter to use to execute the requests.
      # @return a void
      def initialize(request_adapter, backing_store = nil)
        super({}, request_adapter, "{+baseurl}")
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_serializer(MicrosoftKiotaSerializationJson::JsonSerializationWriterFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_serializer(MicrosoftKiotaSerializationText::TextSerializationWriterFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_serializer(MicrosoftKiotaSerializationForm::FormSerializationWriterFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_serializer(MicrosoftKiotaSerializationMultipart::MultipartSerializationWriterFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_deserializer(MicrosoftKiotaSerializationJson::JsonParseNodeFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_deserializer(MicrosoftKiotaSerializationText::TextParseNodeFactory)
        MicrosoftKiotaAbstractions::ApiClientBuilder.register_default_deserializer(MicrosoftKiotaSerializationForm::FormParseNodeFactory)
        @request_adapter.enable_backing_store(backing_store)
        @request_adapter.set_base_url("http://localhost:3000/api") if @request_adapter.get_base_url.nil? || @request_adapter.get_base_url.empty?
        @path_parameters["baseurl"] = @request_adapter.get_base_url
      end
    end
  end
end
