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
     * Gets the coversAutomationEmail property value. For email.unsubscribed, require the source opted out of to cover this Automation&apos;smarketing email. Use true to match this Automation, its Topic, or all marketing email.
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
        deserializerMap.put("coversAutomationEmail", (n) -> { this.setCoversAutomationEmail(n.getBooleanValue()); });
        deserializerMap.put("filter", (n) -> { this.setFilter(n.getObjectValue(EventFilter::createFromDiscriminatorValue)); });
        deserializerMap.put("selection", (n) -> { this.setSelection(n.getObjectValue(AutomationExitSelection::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the filter property value. An Event matcher&apos;s filter (ADR 0133): the tests of the Event&apos;s own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
     * @return a {@link EventFilter}
     */
    @jakarta.annotation.Nullable
    public EventFilter getFilter() {
        return this.backingStore.get("filter");
    }
    /**
     * Gets the selection property value. The selection property
     * @return a {@link AutomationExitSelection}
     */
    @jakarta.annotation.Nullable
    public AutomationExitSelection getSelection() {
        return this.backingStore.get("selection");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("coversAutomationEmail", this.getCoversAutomationEmail());
        writer.writeObjectValue("filter", this.getFilter());
        writer.writeObjectValue("selection", this.getSelection());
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
     * Sets the coversAutomationEmail property value. For email.unsubscribed, require the source opted out of to cover this Automation&apos;smarketing email. Use true to match this Automation, its Topic, or all marketing email.
     * @param value Value to set for the coversAutomationEmail property.
     */
    public void setCoversAutomationEmail(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("coversAutomationEmail", value);
    }
    /**
     * Sets the filter property value. An Event matcher&apos;s filter (ADR 0133): the tests of the Event&apos;s own properties it holds. Aproperty the Event lacks, or holds with another type, fails its test, so a `not` over it holds.
     * @param value Value to set for the filter property.
     */
    public void setFilter(@jakarta.annotation.Nullable final EventFilter value) {
        this.backingStore.set("filter", value);
    }
    /**
     * Sets the selection property value. The selection property
     * @param value Value to set for the selection property.
     */
    public void setSelection(@jakarta.annotation.Nullable final AutomationExitSelection value) {
        this.backingStore.set("selection", value);
    }
}
