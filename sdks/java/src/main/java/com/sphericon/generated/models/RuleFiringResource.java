package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One execution of a Rule for one Event, with what each Action did. Erased with the Contact.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleFiringResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleFiringResource} and sets the default values.
     */
    public RuleFiringResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleFiringResource}
     */
    @jakarta.annotation.Nonnull
    public static RuleFiringResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RuleFiringResource();
    }
    /**
     * Gets the action property value. The Trigger event: the action of the Event that fired the Rule
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAction() {
        return this.backingStore.get("action");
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
     * Gets the completedAt property value. When the last Action finished; absent while Actions are still to run
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCompletedAt() {
        return this.backingStore.get("completedAt");
    }
    /**
     * Gets the contactId property value. The Contact the Event was for
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the createdAt property value. When the Rule fired
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the eventSourceId property value. The Event&apos;s source id: the same Event delivered twice fires a Rule once
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEventSourceId() {
        return this.backingStore.get("eventSourceId");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("completedAt", (n) -> { this.setCompletedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("eventSourceId", (n) -> { this.setEventSourceId(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("results", (n) -> { this.setResults(n.getCollectionOfObjectValues(RuleActionResult::createFromDiscriminatorValue)); });
        deserializerMap.put("ruleId", (n) -> { this.setRuleId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the results property value. One result per Action run so far, in the Rule&apos;s order
     * @return a {@link java.util.List<RuleActionResult>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<RuleActionResult> getResults() {
        return this.backingStore.get("results");
    }
    /**
     * Gets the ruleId property value. The Rule that fired
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getRuleId() {
        return this.backingStore.get("ruleId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeOffsetDateTimeValue("completedAt", this.getCompletedAt());
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("eventSourceId", this.getEventSourceId());
        writer.writeStringValue("id", this.getId());
        writer.writeCollectionOfObjectValues("results", this.getResults());
        writer.writeStringValue("ruleId", this.getRuleId());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. The Trigger event: the action of the Event that fired the Rule
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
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
     * Sets the completedAt property value. When the last Action finished; absent while Actions are still to run
     * @param value Value to set for the completedAt property.
     */
    public void setCompletedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("completedAt", value);
    }
    /**
     * Sets the contactId property value. The Contact the Event was for
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the createdAt property value. When the Rule fired
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the eventSourceId property value. The Event&apos;s source id: the same Event delivered twice fires a Rule once
     * @param value Value to set for the eventSourceId property.
     */
    public void setEventSourceId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("eventSourceId", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the results property value. One result per Action run so far, in the Rule&apos;s order
     * @param value Value to set for the results property.
     */
    public void setResults(@jakarta.annotation.Nullable final java.util.List<RuleActionResult> value) {
        this.backingStore.set("results", value);
    }
    /**
     * Sets the ruleId property value. The Rule that fired
     * @param value Value to set for the ruleId property.
     */
    public void setRuleId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("ruleId", value);
    }
}
