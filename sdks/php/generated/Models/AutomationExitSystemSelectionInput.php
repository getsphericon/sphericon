<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

class AutomationExitSystemSelectionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationExitSystemSelectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationExitSystemSelectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationExitSystemSelectionInput {
        return new AutomationExitSystemSelectionInput();
    }

    /**
     * Gets the action property value. System Event actions eligible for Automation exit on at least one Channel.
     * @return AutomationExitAction|null
    */
    public function getAction(): ?AutomationExitAction {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || $val instanceof AutomationExitAction) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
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
            'action' => fn(ParseNode $n) => $o->setAction($n->getEnumValue(AutomationExitAction::class)),
            'channels' => fn(ParseNode $n) => $o->setChannels($n->getCollectionOfEnumValues(ChannelStateChannel::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AutomationExitSystemSelectionInput_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AutomationExitSystemSelectionInput_kind|null
    */
    public function getKind(): ?AutomationExitSystemSelectionInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AutomationExitSystemSelectionInput_kind) {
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
    }

    /**
     * Sets the action property value. System Event actions eligible for Automation exit on at least one Channel.
     * @param AutomationExitAction|null $value Value to set for the action property.
    */
    public function setAction(?AutomationExitAction $value): void {
        $this->getBackingStore()->set('action', $value);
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
     * @param AutomationExitSystemSelectionInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AutomationExitSystemSelectionInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
