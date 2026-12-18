<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A System event selected to start an Automation. All applicable Channels are selected by default.
*/
class AutomationStartSystemSelection implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStartSystemSelection and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStartSystemSelection
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStartSystemSelection {
        return new AutomationStartSystemSelection();
    }

    /**
     * Gets the action property value. System Event actions eligible to start an Automation on at least one Channel.
     * @return AutomationStartAction|null
    */
    public function getAction(): ?AutomationStartAction {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || $val instanceof AutomationStartAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channels property value. The channels property
     * @return array<ChannelStateChannel>|null
    */
    public function getChannels(): ?array {
        $val = $this->getBackingStore()->get('channels');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ChannelStateChannel::class);
            /** @var array<ChannelStateChannel>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channels'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'action' => fn(ParseNode $n) => $o->setAction($n->getEnumValue(AutomationStartAction::class)),
            'channels' => fn(ParseNode $n) => $o->setChannels($n->getCollectionOfEnumValues(ChannelStateChannel::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AutomationStartSystemSelection_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AutomationStartSystemSelection_kind|null
    */
    public function getKind(): ?AutomationStartSystemSelection_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AutomationStartSystemSelection_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('action', $this->getAction());
        $writer->writeCollectionOfEnumValues('channels', $this->getChannels());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. System Event actions eligible to start an Automation on at least one Channel.
     * @param AutomationStartAction|null $value Value to set for the action property.
    */
    public function setAction(?AutomationStartAction $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channels property value. The channels property
     * @param array<ChannelStateChannel>|null $value Value to set for the channels property.
    */
    public function setChannels(?array $value): void {
        $this->getBackingStore()->set('channels', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param AutomationStartSystemSelection_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AutomationStartSystemSelection_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
