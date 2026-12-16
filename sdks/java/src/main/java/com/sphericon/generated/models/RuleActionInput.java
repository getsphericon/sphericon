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
 * Composed type wrapper for classes {@link ApplyTagActionInput}, {@link EnrollActionInput}, {@link HttpActionInput}, {@link NotifyActionInput}, {@link RecordOptOutActionInput}, {@link RemoveTagActionInput}, {@link SetFieldActionInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleActionInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleActionInput} and sets the default values.
     */
    public RuleActionInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleActionInput}
     */
    @jakarta.annotation.Nonnull
    public static RuleActionInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final RuleActionInput result = new RuleActionInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("type");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("apply_tag".equalsIgnoreCase(mappingValue)) {
                result.setApplyTagActionInput(new ApplyTagActionInput());
            } else if ("enroll".equalsIgnoreCase(mappingValue)) {
                result.setEnrollActionInput(new EnrollActionInput());
            } else if ("http".equalsIgnoreCase(mappingValue)) {
                result.setHttpActionInput(new HttpActionInput());
            } else if ("notify".equalsIgnoreCase(mappingValue)) {
                result.setNotifyActionInput(new NotifyActionInput());
            } else if ("record_opt_out".equalsIgnoreCase(mappingValue)) {
                result.setRecordOptOutActionInput(new RecordOptOutActionInput());
            } else if ("remove_tag".equalsIgnoreCase(mappingValue)) {
                result.setRemoveTagActionInput(new RemoveTagActionInput());
            } else if ("set_field".equalsIgnoreCase(mappingValue)) {
                result.setSetFieldActionInput(new SetFieldActionInput());
            }
        }
        return result;
    }
    /**
     * Gets the ApplyTagActionInput property value. Composed type representation for type {@link ApplyTagActionInput}
     * @return a {@link ApplyTagActionInput}
     */
    @jakarta.annotation.Nullable
    public ApplyTagActionInput getApplyTagActionInput() {
        return this.backingStore.get("applyTagActionInput");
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
     * Gets the EnrollActionInput property value. Composed type representation for type {@link EnrollActionInput}
     * @return a {@link EnrollActionInput}
     */
    @jakarta.annotation.Nullable
    public EnrollActionInput getEnrollActionInput() {
        return this.backingStore.get("enrollActionInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getApplyTagActionInput() != null) {
            return this.getApplyTagActionInput().getFieldDeserializers();
        } else if (this.getEnrollActionInput() != null) {
            return this.getEnrollActionInput().getFieldDeserializers();
        } else if (this.getHttpActionInput() != null) {
            return this.getHttpActionInput().getFieldDeserializers();
        } else if (this.getNotifyActionInput() != null) {
            return this.getNotifyActionInput().getFieldDeserializers();
        } else if (this.getRecordOptOutActionInput() != null) {
            return this.getRecordOptOutActionInput().getFieldDeserializers();
        } else if (this.getRemoveTagActionInput() != null) {
            return this.getRemoveTagActionInput().getFieldDeserializers();
        } else if (this.getSetFieldActionInput() != null) {
            return this.getSetFieldActionInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the HttpActionInput property value. Composed type representation for type {@link HttpActionInput}
     * @return a {@link HttpActionInput}
     */
    @jakarta.annotation.Nullable
    public HttpActionInput getHttpActionInput() {
        return this.backingStore.get("httpActionInput");
    }
    /**
     * Gets the NotifyActionInput property value. Composed type representation for type {@link NotifyActionInput}
     * @return a {@link NotifyActionInput}
     */
    @jakarta.annotation.Nullable
    public NotifyActionInput getNotifyActionInput() {
        return this.backingStore.get("notifyActionInput");
    }
    /**
     * Gets the RecordOptOutActionInput property value. Composed type representation for type {@link RecordOptOutActionInput}
     * @return a {@link RecordOptOutActionInput}
     */
    @jakarta.annotation.Nullable
    public RecordOptOutActionInput getRecordOptOutActionInput() {
        return this.backingStore.get("recordOptOutActionInput");
    }
    /**
     * Gets the RemoveTagActionInput property value. Composed type representation for type {@link RemoveTagActionInput}
     * @return a {@link RemoveTagActionInput}
     */
    @jakarta.annotation.Nullable
    public RemoveTagActionInput getRemoveTagActionInput() {
        return this.backingStore.get("removeTagActionInput");
    }
    /**
     * Gets the SetFieldActionInput property value. Composed type representation for type {@link SetFieldActionInput}
     * @return a {@link SetFieldActionInput}
     */
    @jakarta.annotation.Nullable
    public SetFieldActionInput getSetFieldActionInput() {
        return this.backingStore.get("setFieldActionInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getApplyTagActionInput() != null) {
            writer.writeObjectValue(null, this.getApplyTagActionInput());
        } else if (this.getEnrollActionInput() != null) {
            writer.writeObjectValue(null, this.getEnrollActionInput());
        } else if (this.getHttpActionInput() != null) {
            writer.writeObjectValue(null, this.getHttpActionInput());
        } else if (this.getNotifyActionInput() != null) {
            writer.writeObjectValue(null, this.getNotifyActionInput());
        } else if (this.getRecordOptOutActionInput() != null) {
            writer.writeObjectValue(null, this.getRecordOptOutActionInput());
        } else if (this.getRemoveTagActionInput() != null) {
            writer.writeObjectValue(null, this.getRemoveTagActionInput());
        } else if (this.getSetFieldActionInput() != null) {
            writer.writeObjectValue(null, this.getSetFieldActionInput());
        }
    }
    /**
     * Sets the ApplyTagActionInput property value. Composed type representation for type {@link ApplyTagActionInput}
     * @param value Value to set for the ApplyTagActionInput property.
     */
    public void setApplyTagActionInput(@jakarta.annotation.Nullable final ApplyTagActionInput value) {
        this.backingStore.set("applyTagActionInput", value);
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
     * Sets the EnrollActionInput property value. Composed type representation for type {@link EnrollActionInput}
     * @param value Value to set for the EnrollActionInput property.
     */
    public void setEnrollActionInput(@jakarta.annotation.Nullable final EnrollActionInput value) {
        this.backingStore.set("enrollActionInput", value);
    }
    /**
     * Sets the HttpActionInput property value. Composed type representation for type {@link HttpActionInput}
     * @param value Value to set for the HttpActionInput property.
     */
    public void setHttpActionInput(@jakarta.annotation.Nullable final HttpActionInput value) {
        this.backingStore.set("httpActionInput", value);
    }
    /**
     * Sets the NotifyActionInput property value. Composed type representation for type {@link NotifyActionInput}
     * @param value Value to set for the NotifyActionInput property.
     */
    public void setNotifyActionInput(@jakarta.annotation.Nullable final NotifyActionInput value) {
        this.backingStore.set("notifyActionInput", value);
    }
    /**
     * Sets the RecordOptOutActionInput property value. Composed type representation for type {@link RecordOptOutActionInput}
     * @param value Value to set for the RecordOptOutActionInput property.
     */
    public void setRecordOptOutActionInput(@jakarta.annotation.Nullable final RecordOptOutActionInput value) {
        this.backingStore.set("recordOptOutActionInput", value);
    }
    /**
     * Sets the RemoveTagActionInput property value. Composed type representation for type {@link RemoveTagActionInput}
     * @param value Value to set for the RemoveTagActionInput property.
     */
    public void setRemoveTagActionInput(@jakarta.annotation.Nullable final RemoveTagActionInput value) {
        this.backingStore.set("removeTagActionInput", value);
    }
    /**
     * Sets the SetFieldActionInput property value. Composed type representation for type {@link SetFieldActionInput}
     * @param value Value to set for the SetFieldActionInput property.
     */
    public void setSetFieldActionInput(@jakarta.annotation.Nullable final SetFieldActionInput value) {
        this.backingStore.set("setFieldActionInput", value);
    }
}
