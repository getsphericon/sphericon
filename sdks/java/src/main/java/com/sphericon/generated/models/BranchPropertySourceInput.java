package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link AwaitedSourceInput}, {@link HttpSourceInput}, {@link TriggerSourceInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchPropertySourceInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchPropertySourceInput} and sets the default values.
     */
    public BranchPropertySourceInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchPropertySourceInput}
     */
    @jakarta.annotation.Nonnull
    public static BranchPropertySourceInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final BranchPropertySourceInput result = new BranchPropertySourceInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("awaited".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedSourceInput(new AwaitedSourceInput());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpSourceInput(new HttpSourceInput());
            } else if ("trigger".equalsIgnoreCase(mappingValue)) {
                result.setTriggerSourceInput(new TriggerSourceInput());
            }
        }
        return result;
    }
    /**
     * Gets the AwaitedSourceInput property value. Composed type representation for type {@link AwaitedSourceInput}
     * @return a {@link AwaitedSourceInput}
     */
    @jakarta.annotation.Nullable
    public AwaitedSourceInput getAwaitedSourceInput() {
        return this.backingStore.get("awaitedSourceInput");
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getAwaitedSourceInput() != null) {
            return this.getAwaitedSourceInput().getFieldDeserializers();
        } else if (this.getHttpSourceInput() != null) {
            return this.getHttpSourceInput().getFieldDeserializers();
        } else if (this.getTriggerSourceInput() != null) {
            return this.getTriggerSourceInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpSourceInput property value. Composed type representation for type {@link HttpSourceInput}
     * @return a {@link HttpSourceInput}
     */
    @jakarta.annotation.Nullable
    public HttpSourceInput getHttpSourceInput() {
        return this.backingStore.get("httpSourceInput");
    }
    /**
     * Gets the TriggerSourceInput property value. Composed type representation for type {@link TriggerSourceInput}
     * @return a {@link TriggerSourceInput}
     */
    @jakarta.annotation.Nullable
    public TriggerSourceInput getTriggerSourceInput() {
        return this.backingStore.get("triggerSourceInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAwaitedSourceInput() != null) {
            writer.writeObjectValue(null, this.getAwaitedSourceInput());
        } else if (this.getHttpSourceInput() != null) {
            writer.writeObjectValue(null, this.getHttpSourceInput());
        } else if (this.getTriggerSourceInput() != null) {
            writer.writeObjectValue(null, this.getTriggerSourceInput());
        }
    }
    /**
     * Sets the AwaitedSourceInput property value. Composed type representation for type {@link AwaitedSourceInput}
     * @param value Value to set for the AwaitedSourceInput property.
     */
    public void setAwaitedSourceInput(@jakarta.annotation.Nullable final AwaitedSourceInput value) {
        this.backingStore.set("awaitedSourceInput", value);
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
     * Sets the HttpSourceInput property value. Composed type representation for type {@link HttpSourceInput}
     * @param value Value to set for the HttpSourceInput property.
     */
    public void setHttpSourceInput(@jakarta.annotation.Nullable final HttpSourceInput value) {
        this.backingStore.set("httpSourceInput", value);
    }
    /**
     * Sets the TriggerSourceInput property value. Composed type representation for type {@link TriggerSourceInput}
     * @param value Value to set for the TriggerSourceInput property.
     */
    public void setTriggerSourceInput(@jakarta.annotation.Nullable final TriggerSourceInput value) {
        this.backingStore.set("triggerSourceInput", value);
    }
}
