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
 * Composed type wrapper for classes {@link TestSendEmailBroadcastInput}, {@link TestSendSmsBroadcastInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TestSendBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TestSendBroadcastInput} and sets the default values.
     */
    public TestSendBroadcastInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TestSendBroadcastInput}
     */
    @jakarta.annotation.Nonnull
    public static TestSendBroadcastInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final TestSendBroadcastInput result = new TestSendBroadcastInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("channel");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("email".equalsIgnoreCase(mappingValue)) {
                result.setTestSendEmailBroadcastInput(new TestSendEmailBroadcastInput());
            } else if ("sms".equalsIgnoreCase(mappingValue)) {
                result.setTestSendSmsBroadcastInput(new TestSendSmsBroadcastInput());
            }
        }
        return result;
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
        if (this.getTestSendEmailBroadcastInput() != null) {
            return this.getTestSendEmailBroadcastInput().getFieldDeserializers();
        } else if (this.getTestSendSmsBroadcastInput() != null) {
            return this.getTestSendSmsBroadcastInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the TestSendEmailBroadcastInput property value. Composed type representation for type {@link TestSendEmailBroadcastInput}
     * @return a {@link TestSendEmailBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public TestSendEmailBroadcastInput getTestSendEmailBroadcastInput() {
        return this.backingStore.get("testSendEmailBroadcastInput");
    }
    /**
     * Gets the TestSendSmsBroadcastInput property value. Composed type representation for type {@link TestSendSmsBroadcastInput}
     * @return a {@link TestSendSmsBroadcastInput}
     */
    @jakarta.annotation.Nullable
    public TestSendSmsBroadcastInput getTestSendSmsBroadcastInput() {
        return this.backingStore.get("testSendSmsBroadcastInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getTestSendEmailBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getTestSendEmailBroadcastInput());
        } else if (this.getTestSendSmsBroadcastInput() != null) {
            writer.writeObjectValue(null, this.getTestSendSmsBroadcastInput());
        }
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
     * Sets the TestSendEmailBroadcastInput property value. Composed type representation for type {@link TestSendEmailBroadcastInput}
     * @param value Value to set for the TestSendEmailBroadcastInput property.
     */
    public void setTestSendEmailBroadcastInput(@jakarta.annotation.Nullable final TestSendEmailBroadcastInput value) {
        this.backingStore.set("testSendEmailBroadcastInput", value);
    }
    /**
     * Sets the TestSendSmsBroadcastInput property value. Composed type representation for type {@link TestSendSmsBroadcastInput}
     * @param value Value to set for the TestSendSmsBroadcastInput property.
     */
    public void setTestSendSmsBroadcastInput(@jakarta.annotation.Nullable final TestSendSmsBroadcastInput value) {
        this.backingStore.set("testSendSmsBroadcastInput", value);
    }
}
