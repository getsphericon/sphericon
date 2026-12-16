package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The Workspace the token acts in
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WorkspaceResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WorkspaceResource} and sets the default values.
     */
    public WorkspaceResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WorkspaceResource}
     */
    @jakarta.annotation.Nonnull
    public static WorkspaceResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new WorkspaceResource();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the consentStatementRequired property value. Whether a Consent statement (ADR 0268) is still required before marketing email is armed:true while the Instance asks for one, the Workspace does not require confirmed opt-in and noperson has stated, in the console&apos;s Workspace settings, that its list agreed to receive itsmarketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation withan email send step are a 409 consent_statement_required. Read-only: only a person states it.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getConsentStatementRequired() {
        return this.backingStore.get("consentStatementRequired");
    }
    /**
     * Gets the engagementTrackingDefault property value. The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole&apos;s Workspace settings.
     * @return a {@link EngagementTrackingDecision}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingDecision getEngagementTrackingDefault() {
        return this.backingStore.get("engagementTrackingDefault");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("consentStatementRequired", (n) -> { this.setConsentStatementRequired(n.getBooleanValue()); });
        deserializerMap.put("engagementTrackingDefault", (n) -> { this.setEngagementTrackingDefault(n.getEnumValue(EngagementTrackingDecision::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("linkIdentityEnabled", (n) -> { this.setLinkIdentityEnabled(n.getBooleanValue()); });
        deserializerMap.put("linkIdentityHosts", (n) -> { this.setLinkIdentityHosts(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("name", (n) -> { this.setName(n.getStringValue()); });
        deserializerMap.put("postalAddress", (n) -> { this.setPostalAddress(n.getObjectValue(PostalAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("requireConfirmedOptIn", (n) -> { this.setRequireConfirmedOptIn(n.getBooleanValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("sendCap", (n) -> { this.setSendCap(n.getObjectValue(SendCap::createFromDiscriminatorValue)); });
        deserializerMap.put("timezone", (n) -> { this.setTimezone(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The Workspace id: its short opaque public address
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the linkIdentityEnabled property value. Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient&apos;s contact. Read-only: only a person changes it, in the console&apos;s tracking settings.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getLinkIdentityEnabled() {
        return this.backingStore.get("linkIdentityEnabled");
    }
    /**
     * Gets the linkIdentityHosts property value. The hostnames of the Workspace&apos;s own sites a Link identity token may be added to a link of
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getLinkIdentityHosts() {
        return this.backingStore.get("linkIdentityHosts");
    }
    /**
     * Gets the name property value. Display name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getName() {
        return this.backingStore.get("name");
    }
    /**
     * Gets the postalAddress property value. The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console&apos;s Workspace settings.
     * @return a {@link PostalAddress}
     */
    @jakarta.annotation.Nullable
    public PostalAddress getPostalAddress() {
        return this.backingStore.get("postalAddress");
    }
    /**
     * Gets the requireConfirmedOptIn property value. Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace&apos;s choice. Read-only: only a person turns iton, in the console&apos;s Workspace settings, affirming that the current mailable list consented.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getRequireConfirmedOptIn() {
        return this.backingStore.get("requireConfirmedOptIn");
    }
    /**
     * Gets the revision property value. The revision of the Workspace this answer shows (ADR 0119)
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the sendCap property value. The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
     * @return a {@link SendCap}
     */
    @jakarta.annotation.Nullable
    public SendCap getSendCap() {
        return this.backingStore.get("sendCap");
    }
    /**
     * Gets the timezone property value. The IANA time zone every analytics report counts its days in (ADR 0057)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTimezone() {
        return this.backingStore.get("timezone");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("consentStatementRequired", this.getConsentStatementRequired());
        writer.writeEnumValue("engagementTrackingDefault", this.getEngagementTrackingDefault());
        writer.writeStringValue("id", this.getId());
        writer.writeBooleanValue("linkIdentityEnabled", this.getLinkIdentityEnabled());
        writer.writeCollectionOfPrimitiveValues("linkIdentityHosts", this.getLinkIdentityHosts());
        writer.writeStringValue("name", this.getName());
        writer.writeObjectValue("postalAddress", this.getPostalAddress());
        writer.writeBooleanValue("requireConfirmedOptIn", this.getRequireConfirmedOptIn());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("sendCap", this.getSendCap());
        writer.writeStringValue("timezone", this.getTimezone());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the consentStatementRequired property value. Whether a Consent statement (ADR 0268) is still required before marketing email is armed:true while the Instance asks for one, the Workspace does not require confirmed opt-in and noperson has stated, in the console&apos;s Workspace settings, that its list agreed to receive itsmarketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation withan email send step are a 409 consent_statement_required. Read-only: only a person states it.
     * @param value Value to set for the consentStatementRequired property.
     */
    public void setConsentStatementRequired(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("consentStatementRequired", value);
    }
    /**
     * Sets the engagementTrackingDefault property value. The Engagement tracking default (ADR 0120): whether a Destination with no Engagement trackingconsent recorded has its opens and clicks tracked. Read-only: only a person changes it, in theconsole&apos;s Workspace settings.
     * @param value Value to set for the engagementTrackingDefault property.
     */
    public void setEngagementTrackingDefault(@jakarta.annotation.Nullable final EngagementTrackingDecision value) {
        this.backingStore.set("engagementTrackingDefault", value);
    }
    /**
     * Sets the id property value. The Workspace id: its short opaque public address
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the linkIdentityEnabled property value. Whether the click of a tracked link adds a Link identity token to a destination on one of`linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to therecipient&apos;s contact. Read-only: only a person changes it, in the console&apos;s tracking settings.
     * @param value Value to set for the linkIdentityEnabled property.
     */
    public void setLinkIdentityEnabled(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("linkIdentityEnabled", value);
    }
    /**
     * Sets the linkIdentityHosts property value. The hostnames of the Workspace&apos;s own sites a Link identity token may be added to a link of
     * @param value Value to set for the linkIdentityHosts property.
     */
    public void setLinkIdentityHosts(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("linkIdentityHosts", value);
    }
    /**
     * Sets the name property value. Display name
     * @param value Value to set for the name property.
     */
    public void setName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("name", value);
    }
    /**
     * Sets the postalAddress property value. The physical postal address printed in the footer of every marketing email (ADR 0156); nullwhile the Workspace has none, and then Schedule of an email Broadcast and Publish of anAutomation with an email send step are a 409 postal_address_required. Read-only: only a personsets it, in the console&apos;s Workspace settings.
     * @param value Value to set for the postalAddress property.
     */
    public void setPostalAddress(@jakarta.annotation.Nullable final PostalAddress value) {
        this.backingStore.set("postalAddress", value);
    }
    /**
     * Sets the requireConfirmedOptIn property value. Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR0013); off, email is single opt-in by the Workspace&apos;s choice. Read-only: only a person turns iton, in the console&apos;s Workspace settings, affirming that the current mailable list consented.
     * @param value Value to set for the requireConfirmedOptIn property.
     */
    public void setRequireConfirmedOptIn(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("requireConfirmedOptIn", value);
    }
    /**
     * Sets the revision property value. The revision of the Workspace this answer shows (ADR 0119)
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the sendCap property value. The Send cap the platform set on the Workspace, with its sends over the last 24 hours; nullwhen no Send cap applies
     * @param value Value to set for the sendCap property.
     */
    public void setSendCap(@jakarta.annotation.Nullable final SendCap value) {
        this.backingStore.set("sendCap", value);
    }
    /**
     * Sets the timezone property value. The IANA time zone every analytics report counts its days in (ADR 0057)
     * @param value Value to set for the timezone property.
     */
    public void setTimezone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("timezone", value);
    }
}
