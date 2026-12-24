package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an Audit entry says was done, as `&lt;entity&gt;.&lt;verb&gt;`: an action the server records on itsown, or the create, update or delete of an audited object
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AuditAction implements ValuedEnum {
    Api_tokenBootstrap("api_token.bootstrap"),
    ConnectionConfigure("connection.configure"),
    ConnectionSetup_failed("connection.setup_failed"),
    ConnectionBusiness_event_delivery_retry("connection.business_event_delivery_retry"),
    ConnectionBusiness_event_delivery_discard("connection.business_event_delivery_discard"),
    ConnectionBusiness_event_delivery_acknowledge("connection.business_event_delivery_acknowledge"),
    ConnectionCreate("connection.create"),
    ConnectionUpdate("connection.update"),
    ConnectionDelete("connection.delete"),
    ConnectionDiscard("connection.discard"),
    MembershipUpdate("membership.update"),
    MembershipDeactivate("membership.deactivate"),
    MembershipReactivate("membership.reactivate"),
    MembershipDelete("membership.delete"),
    MembershipDomain_join("membership.domain_join"),
    MembershipLink_join("membership.link_join"),
    Join_linkCreate("join_link.create"),
    Join_linkRevoke("join_link.revoke"),
    InvitationCreate("invitation.create"),
    InvitationAccept("invitation.accept"),
    InvitationRevoke("invitation.revoke"),
    UserLogin("user.login"),
    UserIdentity_link("user.identity_link"),
    UserIdentity_unlink("user.identity_unlink"),
    UserEmail_verify("user.email_verify"),
    UserPassword_change("user.password_change"),
    UserSign_out_everywhere("user.sign_out_everywhere"),
    UserSecond_factor_enroll("user.second_factor_enroll"),
    UserSecond_factor_disable("user.second_factor_disable"),
    UserSecond_factor_reset("user.second_factor_reset"),
    UserRecovery_codes_regenerate("user.recovery_codes_regenerate"),
    UserRecovery_code_use("user.recovery_code_use"),
    WorkspaceCreate("workspace.create"),
    WorkspaceUpdate("workspace.update"),
    WorkspaceMarketing_email_armed("workspace.marketing_email_armed"),
    WorkspaceDelete("workspace.delete"),
    WorkspaceRestore("workspace.restore"),
    WorkspaceSuspend("workspace.suspend"),
    WorkspaceUnsuspend("workspace.unsuspend"),
    WorkspaceAbuse_exempt("workspace.abuse_exempt"),
    WorkspaceAbuse_unexempt("workspace.abuse_unexempt"),
    WorkspaceSend_cap_change("workspace.send_cap_change"),
    WorkspaceSending_rules_change("workspace.sending_rules_change"),
    WorkspaceControl_group_change("workspace.control_group_change"),
    ContactImport("contact.import"),
    SegmentErasure("segment.erasure"),
    ContactExport("contact.export"),
    UnsubscribeLift("unsubscribe.lift"),
    Audit_logExport("audit_log.export"),
    Webhook_endpointTest("webhook_endpoint.test"),
    Api_tokenCreate("api_token.create"),
    Api_tokenUpdate("api_token.update"),
    Api_tokenDelete("api_token.delete"),
    Event_sourceCreate("event_source.create"),
    Event_sourceUpdate("event_source.update"),
    Event_sourceDelete("event_source.delete"),
    Event_source_inputCreate("event_source_input.create"),
    Event_source_inputUpdate("event_source_input.update"),
    Event_source_inputArchive("event_source_input.archive"),
    Event_source_inputUnarchive("event_source_input.unarchive"),
    Event_source_inputDelete("event_source_input.delete"),
    Event_source_keyCreate("event_source_key.create"),
    Event_source_keyUpdate("event_source_key.update"),
    Event_source_keyDelete("event_source_key.delete"),
    Integration_key_rotationCreate("integration_key_rotation.create"),
    Integration_key_rotationUpdate("integration_key_rotation.update"),
    Integration_key_rotationDelete("integration_key_rotation.delete"),
    AutomationCreate("automation.create"),
    AutomationUpdate("automation.update"),
    AutomationDelete("automation.delete"),
    AutomationArchive("automation.archive"),
    AutomationUnarchive("automation.unarchive"),
    AutomationPublish("automation.publish"),
    AutomationRevert("automation.revert"),
    AutomationDeactivate("automation.deactivate"),
    Brand_kitCreate("brand_kit.create"),
    Brand_kitUpdate("brand_kit.update"),
    Brand_kitDelete("brand_kit.delete"),
    BroadcastCreate("broadcast.create"),
    BroadcastUpdate("broadcast.update"),
    BroadcastDelete("broadcast.delete"),
    BroadcastArchive("broadcast.archive"),
    BroadcastUnarchive("broadcast.unarchive"),
    ContactCreate("contact.create"),
    ContactUpdate("contact.update"),
    ContactDelete("contact.delete"),
    Custom_fieldCreate("custom_field.create"),
    Custom_fieldUpdate("custom_field.update"),
    Custom_fieldDelete("custom_field.delete"),
    TemplateCreate("template.create"),
    TemplateUpdate("template.update"),
    TemplateDelete("template.delete"),
    HoldCreate("hold.create"),
    HoldUpdate("hold.update"),
    HoldDelete("hold.delete"),
    Identity_secretCreate("identity_secret.create"),
    Identity_secretUpdate("identity_secret.update"),
    Identity_secretDelete("identity_secret.delete"),
    IntegrationCreate("integration.create"),
    IntegrationUpdate("integration.update"),
    IntegrationDelete("integration.delete"),
    IntegrationDiscard("integration.discard"),
    Join_domainCreate("join_domain.create"),
    Join_domainUpdate("join_domain.update"),
    Join_domainDelete("join_domain.delete"),
    Onsite_formCreate("onsite_form.create"),
    Onsite_formUpdate("onsite_form.update"),
    Onsite_formDelete("onsite_form.delete"),
    Onsite_formArchive("onsite_form.archive"),
    Onsite_formUnarchive("onsite_form.unarchive"),
    Onsite_formPublish("onsite_form.publish"),
    Onsite_formRevert("onsite_form.revert"),
    Onsite_formDeactivate("onsite_form.deactivate"),
    RuleCreate("rule.create"),
    RuleUpdate("rule.update"),
    RuleDelete("rule.delete"),
    RuleDiscard("rule.discard"),
    RulePublish("rule.publish"),
    RuleRevert("rule.revert"),
    RuleDeactivate("rule.deactivate"),
    SegmentCreate("segment.create"),
    SegmentUpdate("segment.update"),
    SegmentDelete("segment.delete"),
    SegmentArchive("segment.archive"),
    SegmentUnarchive("segment.unarchive"),
    Sending_domainCreate("sending_domain.create"),
    Sending_domainUpdate("sending_domain.update"),
    Sending_domainDelete("sending_domain.delete"),
    Sending_domainDiscard("sending_domain.discard"),
    TagCreate("tag.create"),
    TagUpdate("tag.update"),
    TagDelete("tag.delete"),
    TopicCreate("topic.create"),
    TopicUpdate("topic.update"),
    TopicDelete("topic.delete"),
    TopicArchive("topic.archive"),
    TopicUnarchive("topic.unarchive"),
    Tracking_domainCreate("tracking_domain.create"),
    Tracking_domainUpdate("tracking_domain.update"),
    Tracking_domainDelete("tracking_domain.delete"),
    Webhook_endpointCreate("webhook_endpoint.create"),
    Webhook_endpointUpdate("webhook_endpoint.update"),
    Webhook_endpointDelete("webhook_endpoint.delete");
    public final String value;
    AuditAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AuditAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "api_token.bootstrap": return Api_tokenBootstrap;
            case "connection.configure": return ConnectionConfigure;
            case "connection.setup_failed": return ConnectionSetup_failed;
            case "connection.business_event_delivery_retry": return ConnectionBusiness_event_delivery_retry;
            case "connection.business_event_delivery_discard": return ConnectionBusiness_event_delivery_discard;
            case "connection.business_event_delivery_acknowledge": return ConnectionBusiness_event_delivery_acknowledge;
            case "connection.create": return ConnectionCreate;
            case "connection.update": return ConnectionUpdate;
            case "connection.delete": return ConnectionDelete;
            case "connection.discard": return ConnectionDiscard;
            case "membership.update": return MembershipUpdate;
            case "membership.deactivate": return MembershipDeactivate;
            case "membership.reactivate": return MembershipReactivate;
            case "membership.delete": return MembershipDelete;
            case "membership.domain_join": return MembershipDomain_join;
            case "membership.link_join": return MembershipLink_join;
            case "join_link.create": return Join_linkCreate;
            case "join_link.revoke": return Join_linkRevoke;
            case "invitation.create": return InvitationCreate;
            case "invitation.accept": return InvitationAccept;
            case "invitation.revoke": return InvitationRevoke;
            case "user.login": return UserLogin;
            case "user.identity_link": return UserIdentity_link;
            case "user.identity_unlink": return UserIdentity_unlink;
            case "user.email_verify": return UserEmail_verify;
            case "user.password_change": return UserPassword_change;
            case "user.sign_out_everywhere": return UserSign_out_everywhere;
            case "user.second_factor_enroll": return UserSecond_factor_enroll;
            case "user.second_factor_disable": return UserSecond_factor_disable;
            case "user.second_factor_reset": return UserSecond_factor_reset;
            case "user.recovery_codes_regenerate": return UserRecovery_codes_regenerate;
            case "user.recovery_code_use": return UserRecovery_code_use;
            case "workspace.create": return WorkspaceCreate;
            case "workspace.update": return WorkspaceUpdate;
            case "workspace.marketing_email_armed": return WorkspaceMarketing_email_armed;
            case "workspace.delete": return WorkspaceDelete;
            case "workspace.restore": return WorkspaceRestore;
            case "workspace.suspend": return WorkspaceSuspend;
            case "workspace.unsuspend": return WorkspaceUnsuspend;
            case "workspace.abuse_exempt": return WorkspaceAbuse_exempt;
            case "workspace.abuse_unexempt": return WorkspaceAbuse_unexempt;
            case "workspace.send_cap_change": return WorkspaceSend_cap_change;
            case "workspace.sending_rules_change": return WorkspaceSending_rules_change;
            case "workspace.control_group_change": return WorkspaceControl_group_change;
            case "contact.import": return ContactImport;
            case "segment.erasure": return SegmentErasure;
            case "contact.export": return ContactExport;
            case "unsubscribe.lift": return UnsubscribeLift;
            case "audit_log.export": return Audit_logExport;
            case "webhook_endpoint.test": return Webhook_endpointTest;
            case "api_token.create": return Api_tokenCreate;
            case "api_token.update": return Api_tokenUpdate;
            case "api_token.delete": return Api_tokenDelete;
            case "event_source.create": return Event_sourceCreate;
            case "event_source.update": return Event_sourceUpdate;
            case "event_source.delete": return Event_sourceDelete;
            case "event_source_input.create": return Event_source_inputCreate;
            case "event_source_input.update": return Event_source_inputUpdate;
            case "event_source_input.archive": return Event_source_inputArchive;
            case "event_source_input.unarchive": return Event_source_inputUnarchive;
            case "event_source_input.delete": return Event_source_inputDelete;
            case "event_source_key.create": return Event_source_keyCreate;
            case "event_source_key.update": return Event_source_keyUpdate;
            case "event_source_key.delete": return Event_source_keyDelete;
            case "integration_key_rotation.create": return Integration_key_rotationCreate;
            case "integration_key_rotation.update": return Integration_key_rotationUpdate;
            case "integration_key_rotation.delete": return Integration_key_rotationDelete;
            case "automation.create": return AutomationCreate;
            case "automation.update": return AutomationUpdate;
            case "automation.delete": return AutomationDelete;
            case "automation.archive": return AutomationArchive;
            case "automation.unarchive": return AutomationUnarchive;
            case "automation.publish": return AutomationPublish;
            case "automation.revert": return AutomationRevert;
            case "automation.deactivate": return AutomationDeactivate;
            case "brand_kit.create": return Brand_kitCreate;
            case "brand_kit.update": return Brand_kitUpdate;
            case "brand_kit.delete": return Brand_kitDelete;
            case "broadcast.create": return BroadcastCreate;
            case "broadcast.update": return BroadcastUpdate;
            case "broadcast.delete": return BroadcastDelete;
            case "broadcast.archive": return BroadcastArchive;
            case "broadcast.unarchive": return BroadcastUnarchive;
            case "contact.create": return ContactCreate;
            case "contact.update": return ContactUpdate;
            case "contact.delete": return ContactDelete;
            case "custom_field.create": return Custom_fieldCreate;
            case "custom_field.update": return Custom_fieldUpdate;
            case "custom_field.delete": return Custom_fieldDelete;
            case "template.create": return TemplateCreate;
            case "template.update": return TemplateUpdate;
            case "template.delete": return TemplateDelete;
            case "hold.create": return HoldCreate;
            case "hold.update": return HoldUpdate;
            case "hold.delete": return HoldDelete;
            case "identity_secret.create": return Identity_secretCreate;
            case "identity_secret.update": return Identity_secretUpdate;
            case "identity_secret.delete": return Identity_secretDelete;
            case "integration.create": return IntegrationCreate;
            case "integration.update": return IntegrationUpdate;
            case "integration.delete": return IntegrationDelete;
            case "integration.discard": return IntegrationDiscard;
            case "join_domain.create": return Join_domainCreate;
            case "join_domain.update": return Join_domainUpdate;
            case "join_domain.delete": return Join_domainDelete;
            case "onsite_form.create": return Onsite_formCreate;
            case "onsite_form.update": return Onsite_formUpdate;
            case "onsite_form.delete": return Onsite_formDelete;
            case "onsite_form.archive": return Onsite_formArchive;
            case "onsite_form.unarchive": return Onsite_formUnarchive;
            case "onsite_form.publish": return Onsite_formPublish;
            case "onsite_form.revert": return Onsite_formRevert;
            case "onsite_form.deactivate": return Onsite_formDeactivate;
            case "rule.create": return RuleCreate;
            case "rule.update": return RuleUpdate;
            case "rule.delete": return RuleDelete;
            case "rule.discard": return RuleDiscard;
            case "rule.publish": return RulePublish;
            case "rule.revert": return RuleRevert;
            case "rule.deactivate": return RuleDeactivate;
            case "segment.create": return SegmentCreate;
            case "segment.update": return SegmentUpdate;
            case "segment.delete": return SegmentDelete;
            case "segment.archive": return SegmentArchive;
            case "segment.unarchive": return SegmentUnarchive;
            case "sending_domain.create": return Sending_domainCreate;
            case "sending_domain.update": return Sending_domainUpdate;
            case "sending_domain.delete": return Sending_domainDelete;
            case "sending_domain.discard": return Sending_domainDiscard;
            case "tag.create": return TagCreate;
            case "tag.update": return TagUpdate;
            case "tag.delete": return TagDelete;
            case "topic.create": return TopicCreate;
            case "topic.update": return TopicUpdate;
            case "topic.delete": return TopicDelete;
            case "topic.archive": return TopicArchive;
            case "topic.unarchive": return TopicUnarchive;
            case "tracking_domain.create": return Tracking_domainCreate;
            case "tracking_domain.update": return Tracking_domainUpdate;
            case "tracking_domain.delete": return Tracking_domainDelete;
            case "webhook_endpoint.create": return Webhook_endpointCreate;
            case "webhook_endpoint.update": return Webhook_endpointUpdate;
            case "webhook_endpoint.delete": return Webhook_endpointDelete;
            default: return null;
        }
    }
}
