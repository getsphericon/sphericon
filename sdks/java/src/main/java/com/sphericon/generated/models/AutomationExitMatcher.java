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
 * An Event matcher that exits an Automation Enrollment.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AutomationExitMatcher implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AutomationExitMatcher} and sets the default values.
     */
    public AutomationExitMatcher() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AutomationExitMatcher}
     */
    @jakarta.annotation.Nonnull
    public static AutomationExitMatcher createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AutomationExitMatcher();
    }
    /**
     * Gets the action property value. The Event action (e.g. &quot;plan_downgraded&quot;, &quot;contact.tagged&quot;). Any customer action; of theemail events only opened, clicked and unsubscribed.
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
     * Gets the coversAutomationEmail property value. For `email.unsubscribed`, require the source actually opted out of to be this Automation,its Topic, or all marketing email. The message that prompted the opt-out does not determinewhich source the Contact left. Omitted or false matches by action and filter alone.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCoversAutomationEmail() {
        return this.backingStore.get("coversAutomationEmail");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("coversAutomationEmail", (n) -> { this.setCoversAutomationEmail(n.getBooleanValue()); });
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilter::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. The tests of the Event&apos;s own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @return a {@link EventFilter}
     */
    @jakarta.annotation.Nullable
    public EventFilter getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeBooleanValue("coversAutomationEmail", this.getCoversAutomationEmail());
        writer.writeObjectValue("filter", this.getFilter());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. The Event action (e.g. &quot;plan_downgraded&quot;, &quot;contact.tagged&quot;). Any customer action; of theemail events only opened, clicked and unsubscribed.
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
     * Sets the coversAutomationEmail property value. For `email.unsubscribed`, require the source actually opted out of to be this Automation,its Topic, or all marketing email. The message that prompted the opt-out does not determinewhich source the Contact left. Omitted or false matches by action and filter alone.
     * @param value Value to set for the coversAutomationEmail property.
     */
    public void setCoversAutomationEmail(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("coversAutomationEmail", value);
    }
    /**
     * Sets the filter property value. The tests of the Event&apos;s own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message&apos;s sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilter value) {
        this.backingStore.set("filter", value);
    }
}
