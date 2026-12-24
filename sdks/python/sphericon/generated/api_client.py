from __future__ import annotations
from collections.abc import Callable
from kiota_abstractions.api_client_builder import enable_backing_store_for_serialization_writer_factory, register_default_deserializer, register_default_serializer
from kiota_abstractions.base_request_builder import BaseRequestBuilder
from kiota_abstractions.get_path_parameters import get_path_parameters
from kiota_abstractions.request_adapter import RequestAdapter
from kiota_abstractions.serialization import ParseNodeFactoryRegistry, SerializationWriterFactoryRegistry
from kiota_abstractions.store import BackingStoreFactory, BackingStoreFactorySingleton
from kiota_serialization_form.form_parse_node_factory import FormParseNodeFactory
from kiota_serialization_form.form_serialization_writer_factory import FormSerializationWriterFactory
from kiota_serialization_json.json_parse_node_factory import JsonParseNodeFactory
from kiota_serialization_json.json_serialization_writer_factory import JsonSerializationWriterFactory
from kiota_serialization_multipart.multipart_serialization_writer_factory import MultipartSerializationWriterFactory
from kiota_serialization_text.text_parse_node_factory import TextParseNodeFactory
from kiota_serialization_text.text_serialization_writer_factory import TextSerializationWriterFactory
from typing import Any, Optional, TYPE_CHECKING, Union

if TYPE_CHECKING:
    from .analytics.analytics_request_builder import AnalyticsRequestBuilder
    from .attention.attention_request_builder import AttentionRequestBuilder
    from .audit_entries.audit_entries_request_builder import AuditEntriesRequestBuilder
    from .automations.automations_request_builder import AutomationsRequestBuilder
    from .brand_kit.brand_kit_request_builder import BrandKitRequestBuilder
    from .broadcasts.broadcasts_request_builder import BroadcastsRequestBuilder
    from .business_event_deliveries.business_event_deliveries_request_builder import BusinessEventDeliveriesRequestBuilder
    from .captured_messages.captured_messages_request_builder import CapturedMessagesRequestBuilder
    from .confirmations.confirmations_request_builder import ConfirmationsRequestBuilder
    from .connections.connections_request_builder import ConnectionsRequestBuilder
    from .contacts.contacts_request_builder import ContactsRequestBuilder
    from .custom_fields.custom_fields_request_builder import CustomFieldsRequestBuilder
    from .destination_lookups.destination_lookups_request_builder import DestinationLookupsRequestBuilder
    from .emails.emails_request_builder import EmailsRequestBuilder
    from .email_broadcasts.email_broadcasts_request_builder import EmailBroadcastsRequestBuilder
    from .email_lint_reports.email_lint_reports_request_builder import EmailLintReportsRequestBuilder
    from .engagement_tracking_consents.engagement_tracking_consents_request_builder import EngagementTrackingConsentsRequestBuilder
    from .engagement_tracking_grants.engagement_tracking_grants_request_builder import EngagementTrackingGrantsRequestBuilder
    from .engagement_tracking_refusals.engagement_tracking_refusals_request_builder import EngagementTrackingRefusalsRequestBuilder
    from .enrollments.enrollments_request_builder import EnrollmentsRequestBuilder
    from .events.events_request_builder import EventsRequestBuilder
    from .http_step_previews.http_step_previews_request_builder import HttpStepPreviewsRequestBuilder
    from .initial_tokens.initial_tokens_request_builder import InitialTokensRequestBuilder
    from .integrations.integrations_request_builder import IntegrationsRequestBuilder
    from .me.me_request_builder import MeRequestBuilder
    from .messages.messages_request_builder import MessagesRequestBuilder
    from .preference_links.preference_links_request_builder import PreferenceLinksRequestBuilder
    from .privacy_data_exports.privacy_data_exports_request_builder import PrivacyDataExportsRequestBuilder
    from .privacy_erasures.privacy_erasures_request_builder import PrivacyErasuresRequestBuilder
    from .providers.providers_request_builder import ProvidersRequestBuilder
    from .rules.rules_request_builder import RulesRequestBuilder
    from .segments.segments_request_builder import SegmentsRequestBuilder
    from .sending_domains.sending_domains_request_builder import SendingDomainsRequestBuilder
    from .sms_broadcasts.sms_broadcasts_request_builder import SmsBroadcastsRequestBuilder
    from .suppressions.suppressions_request_builder import SuppressionsRequestBuilder
    from .tags.tags_request_builder import TagsRequestBuilder
    from .telegram_broadcasts.telegram_broadcasts_request_builder import TelegramBroadcastsRequestBuilder
    from .templates.templates_request_builder import TemplatesRequestBuilder
    from .tokens.tokens_request_builder import TokensRequestBuilder
    from .topics.topics_request_builder import TopicsRequestBuilder
    from .tracking_domains.tracking_domains_request_builder import TrackingDomainsRequestBuilder
    from .unsubscribes.unsubscribes_request_builder import UnsubscribesRequestBuilder
    from .unsubscribe_lifts.unsubscribe_lifts_request_builder import UnsubscribeLiftsRequestBuilder
    from .visitors.visitors_request_builder import VisitorsRequestBuilder
    from .webhooks.webhooks_request_builder import WebhooksRequestBuilder
    from .webhook_attempts.webhook_attempts_request_builder import WebhookAttemptsRequestBuilder
    from .workspace.workspace_request_builder import WorkspaceRequestBuilder

class ApiClient(BaseRequestBuilder):
    """
    The main entry point of the SDK, exposes the configuration and the fluent API.
    """
    def __init__(self,request_adapter: RequestAdapter, backing_store: Optional[BackingStoreFactory] = None) -> None:
        """
        Instantiates a new ApiClient and sets the default values.
        param backing_store: The backing store to use for the models.
        param request_adapter: The request adapter to use to execute the requests.
        Returns: None
        """
        if request_adapter is None:
            raise TypeError("request_adapter cannot be null.")
        super().__init__(request_adapter, "{+baseurl}", None)
        register_default_serializer(JsonSerializationWriterFactory)
        register_default_serializer(TextSerializationWriterFactory)
        register_default_serializer(FormSerializationWriterFactory)
        register_default_serializer(MultipartSerializationWriterFactory)
        register_default_deserializer(JsonParseNodeFactory)
        register_default_deserializer(TextParseNodeFactory)
        register_default_deserializer(FormParseNodeFactory)
        if not self.request_adapter.base_url:
            self.request_adapter.base_url = "http://localhost:3000/api"
        self.path_parameters["base_url"] = self.request_adapter.base_url
        self.request_adapter.enable_backing_store(backing_store)
    
    @property
    def analytics(self) -> AnalyticsRequestBuilder:
        """
        The analytics property
        """
        from .analytics.analytics_request_builder import AnalyticsRequestBuilder

        return AnalyticsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def attention(self) -> AttentionRequestBuilder:
        """
        The attention property
        """
        from .attention.attention_request_builder import AttentionRequestBuilder

        return AttentionRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def audit_entries(self) -> AuditEntriesRequestBuilder:
        """
        The auditEntries property
        """
        from .audit_entries.audit_entries_request_builder import AuditEntriesRequestBuilder

        return AuditEntriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def automations(self) -> AutomationsRequestBuilder:
        """
        The automations property
        """
        from .automations.automations_request_builder import AutomationsRequestBuilder

        return AutomationsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def brand_kit(self) -> BrandKitRequestBuilder:
        """
        The brandKit property
        """
        from .brand_kit.brand_kit_request_builder import BrandKitRequestBuilder

        return BrandKitRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def broadcasts(self) -> BroadcastsRequestBuilder:
        """
        The broadcasts property
        """
        from .broadcasts.broadcasts_request_builder import BroadcastsRequestBuilder

        return BroadcastsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def business_event_deliveries(self) -> BusinessEventDeliveriesRequestBuilder:
        """
        The businessEventDeliveries property
        """
        from .business_event_deliveries.business_event_deliveries_request_builder import BusinessEventDeliveriesRequestBuilder

        return BusinessEventDeliveriesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def captured_messages(self) -> CapturedMessagesRequestBuilder:
        """
        The capturedMessages property
        """
        from .captured_messages.captured_messages_request_builder import CapturedMessagesRequestBuilder

        return CapturedMessagesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def confirmations(self) -> ConfirmationsRequestBuilder:
        """
        The confirmations property
        """
        from .confirmations.confirmations_request_builder import ConfirmationsRequestBuilder

        return ConfirmationsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def connections(self) -> ConnectionsRequestBuilder:
        """
        The connections property
        """
        from .connections.connections_request_builder import ConnectionsRequestBuilder

        return ConnectionsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def contacts(self) -> ContactsRequestBuilder:
        """
        The contacts property
        """
        from .contacts.contacts_request_builder import ContactsRequestBuilder

        return ContactsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def custom_fields(self) -> CustomFieldsRequestBuilder:
        """
        The customFields property
        """
        from .custom_fields.custom_fields_request_builder import CustomFieldsRequestBuilder

        return CustomFieldsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def destination_lookups(self) -> DestinationLookupsRequestBuilder:
        """
        The destinationLookups property
        """
        from .destination_lookups.destination_lookups_request_builder import DestinationLookupsRequestBuilder

        return DestinationLookupsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def email_broadcasts(self) -> EmailBroadcastsRequestBuilder:
        """
        The emailBroadcasts property
        """
        from .email_broadcasts.email_broadcasts_request_builder import EmailBroadcastsRequestBuilder

        return EmailBroadcastsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def email_lint_reports(self) -> EmailLintReportsRequestBuilder:
        """
        The emailLintReports property
        """
        from .email_lint_reports.email_lint_reports_request_builder import EmailLintReportsRequestBuilder

        return EmailLintReportsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def emails(self) -> EmailsRequestBuilder:
        """
        The emails property
        """
        from .emails.emails_request_builder import EmailsRequestBuilder

        return EmailsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def engagement_tracking_consents(self) -> EngagementTrackingConsentsRequestBuilder:
        """
        The engagementTrackingConsents property
        """
        from .engagement_tracking_consents.engagement_tracking_consents_request_builder import EngagementTrackingConsentsRequestBuilder

        return EngagementTrackingConsentsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def engagement_tracking_grants(self) -> EngagementTrackingGrantsRequestBuilder:
        """
        The engagementTrackingGrants property
        """
        from .engagement_tracking_grants.engagement_tracking_grants_request_builder import EngagementTrackingGrantsRequestBuilder

        return EngagementTrackingGrantsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def engagement_tracking_refusals(self) -> EngagementTrackingRefusalsRequestBuilder:
        """
        The engagementTrackingRefusals property
        """
        from .engagement_tracking_refusals.engagement_tracking_refusals_request_builder import EngagementTrackingRefusalsRequestBuilder

        return EngagementTrackingRefusalsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def enrollments(self) -> EnrollmentsRequestBuilder:
        """
        The enrollments property
        """
        from .enrollments.enrollments_request_builder import EnrollmentsRequestBuilder

        return EnrollmentsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def events(self) -> EventsRequestBuilder:
        """
        The events property
        """
        from .events.events_request_builder import EventsRequestBuilder

        return EventsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def http_step_previews(self) -> HttpStepPreviewsRequestBuilder:
        """
        The httpStepPreviews property
        """
        from .http_step_previews.http_step_previews_request_builder import HttpStepPreviewsRequestBuilder

        return HttpStepPreviewsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def initial_tokens(self) -> InitialTokensRequestBuilder:
        """
        The initialTokens property
        """
        from .initial_tokens.initial_tokens_request_builder import InitialTokensRequestBuilder

        return InitialTokensRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def integrations(self) -> IntegrationsRequestBuilder:
        """
        The integrations property
        """
        from .integrations.integrations_request_builder import IntegrationsRequestBuilder

        return IntegrationsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def me(self) -> MeRequestBuilder:
        """
        The me property
        """
        from .me.me_request_builder import MeRequestBuilder

        return MeRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def messages(self) -> MessagesRequestBuilder:
        """
        The messages property
        """
        from .messages.messages_request_builder import MessagesRequestBuilder

        return MessagesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def preference_links(self) -> PreferenceLinksRequestBuilder:
        """
        The preferenceLinks property
        """
        from .preference_links.preference_links_request_builder import PreferenceLinksRequestBuilder

        return PreferenceLinksRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def privacy_data_exports(self) -> PrivacyDataExportsRequestBuilder:
        """
        The privacyDataExports property
        """
        from .privacy_data_exports.privacy_data_exports_request_builder import PrivacyDataExportsRequestBuilder

        return PrivacyDataExportsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def privacy_erasures(self) -> PrivacyErasuresRequestBuilder:
        """
        The privacyErasures property
        """
        from .privacy_erasures.privacy_erasures_request_builder import PrivacyErasuresRequestBuilder

        return PrivacyErasuresRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def providers(self) -> ProvidersRequestBuilder:
        """
        The providers property
        """
        from .providers.providers_request_builder import ProvidersRequestBuilder

        return ProvidersRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def rules(self) -> RulesRequestBuilder:
        """
        The rules property
        """
        from .rules.rules_request_builder import RulesRequestBuilder

        return RulesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def segments(self) -> SegmentsRequestBuilder:
        """
        The segments property
        """
        from .segments.segments_request_builder import SegmentsRequestBuilder

        return SegmentsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sending_domains(self) -> SendingDomainsRequestBuilder:
        """
        The sendingDomains property
        """
        from .sending_domains.sending_domains_request_builder import SendingDomainsRequestBuilder

        return SendingDomainsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def sms_broadcasts(self) -> SmsBroadcastsRequestBuilder:
        """
        The smsBroadcasts property
        """
        from .sms_broadcasts.sms_broadcasts_request_builder import SmsBroadcastsRequestBuilder

        return SmsBroadcastsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def suppressions(self) -> SuppressionsRequestBuilder:
        """
        The suppressions property
        """
        from .suppressions.suppressions_request_builder import SuppressionsRequestBuilder

        return SuppressionsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def tags(self) -> TagsRequestBuilder:
        """
        The tags property
        """
        from .tags.tags_request_builder import TagsRequestBuilder

        return TagsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def telegram_broadcasts(self) -> TelegramBroadcastsRequestBuilder:
        """
        The telegramBroadcasts property
        """
        from .telegram_broadcasts.telegram_broadcasts_request_builder import TelegramBroadcastsRequestBuilder

        return TelegramBroadcastsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def templates(self) -> TemplatesRequestBuilder:
        """
        The templates property
        """
        from .templates.templates_request_builder import TemplatesRequestBuilder

        return TemplatesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def tokens(self) -> TokensRequestBuilder:
        """
        The tokens property
        """
        from .tokens.tokens_request_builder import TokensRequestBuilder

        return TokensRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def topics(self) -> TopicsRequestBuilder:
        """
        The topics property
        """
        from .topics.topics_request_builder import TopicsRequestBuilder

        return TopicsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def tracking_domains(self) -> TrackingDomainsRequestBuilder:
        """
        The trackingDomains property
        """
        from .tracking_domains.tracking_domains_request_builder import TrackingDomainsRequestBuilder

        return TrackingDomainsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def unsubscribe_lifts(self) -> UnsubscribeLiftsRequestBuilder:
        """
        The unsubscribeLifts property
        """
        from .unsubscribe_lifts.unsubscribe_lifts_request_builder import UnsubscribeLiftsRequestBuilder

        return UnsubscribeLiftsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def unsubscribes(self) -> UnsubscribesRequestBuilder:
        """
        The unsubscribes property
        """
        from .unsubscribes.unsubscribes_request_builder import UnsubscribesRequestBuilder

        return UnsubscribesRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def visitors(self) -> VisitorsRequestBuilder:
        """
        The visitors property
        """
        from .visitors.visitors_request_builder import VisitorsRequestBuilder

        return VisitorsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def webhook_attempts(self) -> WebhookAttemptsRequestBuilder:
        """
        The webhookAttempts property
        """
        from .webhook_attempts.webhook_attempts_request_builder import WebhookAttemptsRequestBuilder

        return WebhookAttemptsRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def webhooks(self) -> WebhooksRequestBuilder:
        """
        The webhooks property
        """
        from .webhooks.webhooks_request_builder import WebhooksRequestBuilder

        return WebhooksRequestBuilder(self.request_adapter, self.path_parameters)
    
    @property
    def workspace(self) -> WorkspaceRequestBuilder:
        """
        The workspace property
        """
        from .workspace.workspace_request_builder import WorkspaceRequestBuilder

        return WorkspaceRequestBuilder(self.request_adapter, self.path_parameters)
    

