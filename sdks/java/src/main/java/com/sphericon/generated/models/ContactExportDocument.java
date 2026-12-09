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
 * Everything held about one contact (subject access, GDPR Art. 15/20). Thedownload is this document streamed member by member; rendered message bodiesare never part of it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactExportDocument implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactExportDocument} and sets the default values.
     */
    public ContactExportDocument() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactExportDocument}
     */
    @jakarta.annotation.Nonnull
    public static ContactExportDocument createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactExportDocument();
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
     * Gets the broadcastRecipients property value. The contact&apos;s recipient rows in broadcasts
     * @return a {@link java.util.List<ContactExportBroadcastRecipient>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportBroadcastRecipient> getBroadcastRecipients() {
        return this.backingStore.get("broadcastRecipients");
    }
    /**
     * Gets the confirmations property value. Confirmations for the contact&apos;s addresses
     * @return a {@link java.util.List<ContactExportConfirmation>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportConfirmation> getConfirmations() {
        return this.backingStore.get("confirmations");
    }
    /**
     * Gets the contact property value. The contact
     * @return a {@link ContactExportContact}
     */
    @jakarta.annotation.Nullable
    public ContactExportContact getContact() {
        return this.backingStore.get("contact");
    }
    /**
     * Gets the events property value. All events of the contact and its visitors
     * @return a {@link java.util.List<ContactExportEvent>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportEvent> getEvents() {
        return this.backingStore.get("events");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("broadcastRecipients", (n) -> { this.setBroadcastRecipients(n.getCollectionOfObjectValues(ContactExportBroadcastRecipient::createFromDiscriminatorValue)); });
        deserializerMap.put("confirmations", (n) -> { this.setConfirmations(n.getCollectionOfObjectValues(ContactExportConfirmation::createFromDiscriminatorValue)); });
        deserializerMap.put("contact", (n) -> { this.setContact(n.getObjectValue(ContactExportContact::createFromDiscriminatorValue)); });
        deserializerMap.put("events", (n) -> { this.setEvents(n.getCollectionOfObjectValues(ContactExportEvent::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessages", (n) -> { this.setOutboundMessages(n.getCollectionOfObjectValues(ContactExportOutboundMessage::createFromDiscriminatorValue)); });
        deserializerMap.put("suppressions", (n) -> { this.setSuppressions(n.getCollectionOfObjectValues(ContactExportSuppression::createFromDiscriminatorValue)); });
        deserializerMap.put("tags", (n) -> { this.setTags(n.getCollectionOfObjectValues(ContactExportTag::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribes", (n) -> { this.setUnsubscribes(n.getCollectionOfObjectValues(ContactExportUnsubscribe::createFromDiscriminatorValue)); });
        deserializerMap.put("visitors", (n) -> { this.setVisitors(n.getCollectionOfObjectValues(ContactExportVisitor::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the outboundMessages property value. Delivery metadata of messages sent to the contact&apos;s addresses
     * @return a {@link java.util.List<ContactExportOutboundMessage>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportOutboundMessage> getOutboundMessages() {
        return this.backingStore.get("outboundMessages");
    }
    /**
     * Gets the suppressions property value. Suppressions for the contact&apos;s addresses
     * @return a {@link java.util.List<ContactExportSuppression>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportSuppression> getSuppressions() {
        return this.backingStore.get("suppressions");
    }
    /**
     * Gets the tags property value. Tags the contact carries
     * @return a {@link java.util.List<ContactExportTag>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportTag> getTags() {
        return this.backingStore.get("tags");
    }
    /**
     * Gets the unsubscribes property value. Opt-outs for the contact&apos;s addresses
     * @return a {@link java.util.List<ContactExportUnsubscribe>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportUnsubscribe> getUnsubscribes() {
        return this.backingStore.get("unsubscribes");
    }
    /**
     * Gets the visitors property value. Visitors bound to the contact
     * @return a {@link java.util.List<ContactExportVisitor>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ContactExportVisitor> getVisitors() {
        return this.backingStore.get("visitors");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeCollectionOfObjectValues("broadcastRecipients", this.getBroadcastRecipients());
        writer.writeCollectionOfObjectValues("confirmations", this.getConfirmations());
        writer.writeObjectValue("contact", this.getContact());
        writer.writeCollectionOfObjectValues("events", this.getEvents());
        writer.writeCollectionOfObjectValues("outboundMessages", this.getOutboundMessages());
        writer.writeCollectionOfObjectValues("suppressions", this.getSuppressions());
        writer.writeCollectionOfObjectValues("tags", this.getTags());
        writer.writeCollectionOfObjectValues("unsubscribes", this.getUnsubscribes());
        writer.writeCollectionOfObjectValues("visitors", this.getVisitors());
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
     * Sets the broadcastRecipients property value. The contact&apos;s recipient rows in broadcasts
     * @param value Value to set for the broadcastRecipients property.
     */
    public void setBroadcastRecipients(@jakarta.annotation.Nullable final java.util.List<ContactExportBroadcastRecipient> value) {
        this.backingStore.set("broadcastRecipients", value);
    }
    /**
     * Sets the confirmations property value. Confirmations for the contact&apos;s addresses
     * @param value Value to set for the confirmations property.
     */
    public void setConfirmations(@jakarta.annotation.Nullable final java.util.List<ContactExportConfirmation> value) {
        this.backingStore.set("confirmations", value);
    }
    /**
     * Sets the contact property value. The contact
     * @param value Value to set for the contact property.
     */
    public void setContact(@jakarta.annotation.Nullable final ContactExportContact value) {
        this.backingStore.set("contact", value);
    }
    /**
     * Sets the events property value. All events of the contact and its visitors
     * @param value Value to set for the events property.
     */
    public void setEvents(@jakarta.annotation.Nullable final java.util.List<ContactExportEvent> value) {
        this.backingStore.set("events", value);
    }
    /**
     * Sets the outboundMessages property value. Delivery metadata of messages sent to the contact&apos;s addresses
     * @param value Value to set for the outboundMessages property.
     */
    public void setOutboundMessages(@jakarta.annotation.Nullable final java.util.List<ContactExportOutboundMessage> value) {
        this.backingStore.set("outboundMessages", value);
    }
    /**
     * Sets the suppressions property value. Suppressions for the contact&apos;s addresses
     * @param value Value to set for the suppressions property.
     */
    public void setSuppressions(@jakarta.annotation.Nullable final java.util.List<ContactExportSuppression> value) {
        this.backingStore.set("suppressions", value);
    }
    /**
     * Sets the tags property value. Tags the contact carries
     * @param value Value to set for the tags property.
     */
    public void setTags(@jakarta.annotation.Nullable final java.util.List<ContactExportTag> value) {
        this.backingStore.set("tags", value);
    }
    /**
     * Sets the unsubscribes property value. Opt-outs for the contact&apos;s addresses
     * @param value Value to set for the unsubscribes property.
     */
    public void setUnsubscribes(@jakarta.annotation.Nullable final java.util.List<ContactExportUnsubscribe> value) {
        this.backingStore.set("unsubscribes", value);
    }
    /**
     * Sets the visitors property value. Visitors bound to the contact
     * @param value Value to set for the visitors property.
     */
    public void setVisitors(@jakarta.annotation.Nullable final java.util.List<ContactExportVisitor> value) {
        this.backingStore.set("visitors", value);
    }
}
